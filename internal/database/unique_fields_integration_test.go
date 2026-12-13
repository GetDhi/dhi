package database

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"sync"
	"testing"
	"time"
)

func TestUniqueFieldsIntegration(t *testing.T) {
	dsn := os.Getenv("DHI_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set DHI_TEST_DATABASE_URL for isolated PostgreSQL coverage")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	admin, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	namespace := fmt.Sprintf("unique_fields_%d", time.Now().UnixNano())
	if _, err := admin.ExecContext(ctx, "CREATE SCHEMA "+namespace); err != nil {
		t.Fatal(err)
	}
	defer admin.ExecContext(context.Background(), "DROP SCHEMA "+namespace+" CASCADE")
	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	query := parsed.Query()
	query.Set("search_path", namespace)
	parsed.RawQuery = query.Encode()
	db, err := sql.Open("pgx", parsed.String())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(12)
	if _, err := db.ExecContext(ctx, `CREATE TABLE collections (id TEXT PRIMARY KEY, schema JSONB NOT NULL);
 CREATE TABLE entries (id TEXT PRIMARY KEY, collection_id TEXT NOT NULL REFERENCES collections(id), translation_key TEXT NOT NULL, locale TEXT NOT NULL, data JSONB NOT NULL);`); err != nil {
		t.Fatal(err)
	}
	migration, err := migrationFiles.ReadFile("migrations/058_unique_collection_fields.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, string(migration)); err != nil {
		t.Fatal(err)
	}
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	conflict := func(err error) {
		t.Helper()
		v := UniqueFieldViolation(err)
		if v == nil || v.Field != "code" {
			t.Fatalf("expected code uniqueness conflict, got %v", err)
		}
	}
	const uniqueSchema = `{"localized":true,"fields":[{"name":"code","label":"Code","type":"text","unique":true,"localized":false}]}`
	exec(`INSERT INTO collections VALUES ('shared',$1), ('localized', $2), ('other',$1), ('existing','{"fields":[{"name":"code"}]}'), ('concurrent',$1)`, uniqueSchema, `{"localized":true,"fields":[{"name":"code","type":"text","unique":true,"localized":true}]}`)
	insert := func(id, collection, group, locale, data string) error {
		_, err := db.ExecContext(ctx, `INSERT INTO entries VALUES ($1,$2,$3,$4,$5)`, id, collection, group, locale, data)
		return err
	}
	mustInsert := func(id, collection, group, locale, data string) {
		t.Helper()
		if err := insert(id, collection, group, locale, data); err != nil {
			t.Fatal(err)
		}
	}
	mustInsert("one", "shared", "group-a", "en", `{"code":"Alpha"}`)
	conflict(insert("duplicate", "shared", "group-b", "fr", `{"code":"Alpha"}`))
	mustInsert("translation", "shared", "group-a", "fr", `{"code":"Alpha"}`)
	mustInsert("case", "shared", "group-c", "en", `{"code":"alpha"}`)
	mustInsert("other", "other", "group-b", "en", `{"code":"Alpha"}`)
	for i, data := range []string{`{}`, `{"code":null}`, `{"code":""}`, `{"code":"  "}`, `{"code":[]}`, `{"code":{}}`} {
		for j := 0; j < 2; j++ {
			id := fmt.Sprintf("empty-%d-%d", i, j)
			mustInsert(id, "shared", id, "en", data)
		}
	}
	mustInsert("zero", "shared", "zero", "en", `{"code":0}`)
	conflict(insert("zero-duplicate", "shared", "zero-duplicate", "en", `{"code":0.0}`))
	mustInsert("false", "shared", "false", "en", `{"code":false}`)
	conflict(insert("false-duplicate", "shared", "false-duplicate", "en", `{"code":false}`))
	mustInsert("object", "shared", "object", "en", `{"code":{"b":2,"a":1}}`)
	conflict(insert("object-duplicate", "shared", "object-duplicate", "en", `{"code":{"a":1,"b":2}}`))
	var hashesMatch bool
	if err := db.QueryRowContext(ctx, `SELECT jsonb_hash_extended('1'::jsonb,0)=jsonb_hash_extended('1.0'::jsonb,0)`).Scan(&hashesMatch); err != nil || !hashesMatch {
		t.Fatalf("equal numbers do not share a lock: %v", err)
	}

	// Own updates, deletes, and locale moves observe the same rules.
	exec(`UPDATE entries SET data='{"code":"Alpha"}' WHERE id='one'`)
	_, err = db.ExecContext(ctx, `UPDATE entries SET data='{"code":"Alpha"}' WHERE id='case'`)
	conflict(err)
	exec(`DELETE FROM entries WHERE id IN ('one','translation')`)
	mustInsert("reused", "shared", "group-new", "en", `{"code":"Alpha"}`)
	mustInsert("local-en", "localized", "local-a", "en", `{"code":"Same"}`)
	mustInsert("local-fr", "localized", "local-b", "fr", `{"code":"Same"}`)
	conflict(insert("local-duplicate", "localized", "local-c", "en", `{"code":"Same"}`))
	_, err = db.ExecContext(ctx, `UPDATE entries SET locale='en' WHERE id='local-fr'`)
	conflict(err)
	// Removing localization broadens the uniqueness scope and must revalidate.
	_, err = db.ExecContext(ctx, `UPDATE collections SET schema=$1 WHERE id='localized'`, uniqueSchema)
	conflict(err)
	mustInsert("old-a", "existing", "old-a", "en", `{"code":"Duplicate"}`)
	mustInsert("old-b", "existing", "old-b", "en", `{"code":"Duplicate"}`)
	_, err = db.ExecContext(ctx, `UPDATE collections SET schema=$1 WHERE id='existing'`, uniqueSchema)
	conflict(err)
	exec(`DELETE FROM entries WHERE id='old-b'`)
	exec(`UPDATE collections SET schema=$1 WHERE id='existing'`, uniqueSchema)
	conflict(insert("old-c", "existing", "old-c", "en", `{"code":"Duplicate"}`))
	exec(`UPDATE collections SET schema='{"fields":[{"name":"code"}]}' WHERE id='existing'`)
	mustInsert("no-longer-unique", "existing", "old-c", "en", `{"code":"Duplicate"}`)
	// Conflicting concurrent writes must produce exactly one winner.
	var wg sync.WaitGroup
	start := make(chan struct{})
	results := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			id := fmt.Sprintf("race-%d", i)
			results <- insert(id, "concurrent", id, "en", `{"code":"Race"}`)
		}(i)
	}
	close(start)
	wg.Wait()
	close(results)
	winners := 0
	for err := range results {
		if err == nil {
			winners++
		} else {
			conflict(err)
		}
	}
	if winners != 1 {
		t.Fatalf("concurrent winners = %d, want 1", winners)
	}
	// Schema changes cannot miss an entry write that is still committing.
	exec(`INSERT INTO collections VALUES ('schema-race','{"fields":[{"name":"code"}]}')`)
	mustInsert("schema-old", "schema-race", "schema-old", "en", `{"code":"Race"}`)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `INSERT INTO entries VALUES ('schema-new','schema-race','schema-new','en','{"code":"Race"}')`); err != nil {
		t.Fatal(err)
	}
	change := make(chan error, 1)
	go func() {
		_, err := db.ExecContext(ctx, `UPDATE collections SET schema=$1 WHERE id='schema-race'`, uniqueSchema)
		change <- err
	}()
	select {
	case err := <-change:
		t.Fatalf("schema change did not wait for entry transaction: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	conflict(<-change)
}
