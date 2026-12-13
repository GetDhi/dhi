package automation

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"

	"dhi/internal/config"
	"dhi/internal/database"
	"dhi/internal/extensionspec"
)

func TestAutomationWorkflowsIntegration(t *testing.T) {
	dsn := os.Getenv("DHI_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set DHI_TEST_DATABASE_URL for isolated-schema PostgreSQL coverage")
	}
	ctx := context.Background()
	admin, err := database.Open(ctx, config.DatabaseConfig{URL: dsn, MaxOpenConns: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	namespace := fmt.Sprintf("automation_workflows_%d", time.Now().UnixNano())
	if _, err = admin.ExecContext(ctx, "CREATE SCHEMA "+namespace); err != nil {
		t.Fatal(err)
	}
	defer admin.ExecContext(ctx, "DROP SCHEMA "+namespace+" CASCADE")
	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	query := parsed.Query()
	query.Set("search_path", namespace)
	parsed.RawQuery = query.Encode()
	db, err := database.Open(ctx, config.DatabaseConfig{URL: parsed.String(), MaxOpenConns: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.ExecContext(ctx, `CREATE TABLE spaces(id text PRIMARY KEY, slug text, site_settings jsonb);
 INSERT INTO spaces VALUES('one','one','{"regional":{"timezone":"Asia/Kolkata"}}'),('two','two','{}');
 CREATE TABLE audit_logs(id text PRIMARY KEY,space_id text,actor_id text,action text,resource_type text,resource_id text,details jsonb,created_at timestamptz);
 INSERT INTO audit_logs SELECT 'log_'||lpad(i::text,3,'0'),'one','actor_'||i,CASE WHEN i<=110 THEN 'entry.updated' ELSE 'webhook.created' END,CASE WHEN i<=110 THEN 'entry' ELSE 'webhook' END,'resource_'||i,'{}','2026-12-12T12:00:00Z' FROM generate_series(1,137) i;
 INSERT INTO audit_logs VALUES('foreign','two','','private.deleted','private','','{}',NOW());`)
	if err != nil {
		t.Fatal(err)
	}
	migration, err := os.ReadFile("../database/migrations/012_automation.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, string(migration)); err != nil {
		t.Fatal(err)
	}
	service := NewService(db, nil)
	seen := map[string]bool{}
	for page := 1; page <= 6; page++ {
		result, err := service.ListAuditLogs(ctx, "one", AuditLogQuery{Page: page, Limit: 25})
		if err != nil {
			t.Fatal(err)
		}
		if result.Total != 137 || result.Page != page {
			t.Fatalf("unexpected page: %#v", result)
		}
		for _, log := range result.Logs {
			if seen[log.ID] {
				t.Fatal("overlapping pages")
			}
			seen[log.ID] = true
			if log.SpaceID != "one" {
				t.Fatal("space leak")
			}
		}
		if len(result.Actions) != 2 || len(result.Resources) != 2 {
			t.Fatalf("facets must cover entire space: %#v", result)
		}
	}
	if len(seen) != 137 {
		t.Fatalf("lost logs: %d", len(seen))
	}
	result, err := service.ListAuditLogs(ctx, "one", AuditLogQuery{Page: 999, Limit: 25, Action: "webhook.created", Resource: "webhook", Search: "ACTOR_13"})
	if err != nil || result.Total != 8 || result.Page != 1 || len(result.Logs) != 8 {
		t.Fatalf("filtered/clamped page: %#v %v", result, err)
	}
	result, err = service.ListAuditLogs(ctx, "one", AuditLogQuery{Page: 1, Limit: 25, Search: "%"})
	if err != nil || result.Total != 0 {
		t.Fatal("search must treat wildcards literally", err)
	}
	input := CreateFlowInput{Name: "Test flow", TriggerType: "event", TriggerConfig: map[string]any{"event": "entry.created"}, Steps: []FlowStep{{Type: "log", Config: map[string]any{"message": "Hello"}}}, Enabled: true}
	flow, err := service.CreateFlow(ctx, "one", input)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = service.UpdateFlow(ctx, "two", flow.ID, input); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-space update: %v", err)
	}
	service.runFlow(ctx, flow, map[string]any{})
	logged, err := service.ListAuditLogs(ctx, "one", AuditLogQuery{Page: 1, Limit: 25, Action: "flow.log"})
	if err != nil || logged.Total != 1 || logged.Logs[0].Details["message"] != "Hello" {
		t.Fatal("log step did not write audit event", err)
	}
	runs, err := service.ListFlowRuns(ctx, "one", flow.ID, HistoryQuery{})
	if err != nil || len(runs.Runs) != 1 || runs.Runs[0].Status != "success" {
		t.Fatal("flow run was not recorded", err)
	}
	checkHistoryPagination(t, ctx, service, flow)
	input.Name = "Updated"
	input.Enabled = false
	updated, err := service.UpdateFlow(ctx, "one", flow.ID, input)
	if err != nil || updated.Name != "Updated" || updated.Enabled {
		t.Fatalf("update: %#v %v", updated, err)
	}
	input.TriggerType = "schedule"
	input.TriggerConfig = map[string]any{"cron": "0 9 * * *"}
	input.Enabled = true
	updated, err = service.UpdateFlow(ctx, "one", flow.ID, input)
	if err != nil {
		t.Fatal(err)
	}
	location, _ := time.LoadLocation("Asia/Kolkata")
	if updated.NextRunAt == nil || updated.NextRunAt.In(location).Hour() != 9 || updated.NextRunAt.In(location).Minute() != 0 {
		t.Fatalf("site timezone lost: %#v", updated)
	}
	input.Enabled = false
	updated, err = service.UpdateFlow(ctx, "one", flow.ID, input)
	if err != nil || updated.NextRunAt != nil {
		t.Fatal("disabled schedules should not have next run", err)
	}
	if err = service.DeleteFlow(ctx, "two", flow.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-space delete: %v", err)
	}
	if err = service.DeleteFlow(ctx, "one", flow.ID); err != nil {
		t.Fatal(err)
	}
	flows, err := service.ListFlows(ctx, "one")
	if err != nil || len(flows) != 0 {
		t.Fatal("delete failed", err)
	}
	definition := extensionspec.ActionType{
		Key: "review_log", Handler: "log",
		Defaults:     map[string]any{"message": "Saved {{entry.slug}}"},
		ConfigFields: []extensionspec.SettingField{{Key: "message", Label: "Message", Type: "text"}},
	}
	if err = service.runExtensionFlowStep(ctx, "one", "review", definition, FlowStep{}, map[string]any{"entry": map[string]any{"slug": "example"}}); err != nil {
		t.Fatal(err)
	}
	var extensionLogMessage string
	if err = db.QueryRowContext(ctx, `SELECT details->>'message' FROM audit_logs WHERE resource_id='review'`).Scan(&extensionLogMessage); err != nil || extensionLogMessage != "Saved example" {
		t.Fatalf("extension log lost defaults: %q, %v", extensionLogMessage, err)
	}
}

func TestAutomationRequiredFields(t *testing.T) {
	for _, step := range []FlowStep{{Type: "log"}, {Type: "send_email"}, {Type: "http_request"}} {
		if err := validateFlowStep(step, nil); !errors.Is(err, ErrInvalid) {
			t.Fatalf("missing config accepted: %#v", step)
		}
	}
	for _, target := range []string{"/relative", "ftp://example.com/hook", "javascript:alert(1)"} {
		if err := validateWebhookFields("Name", target, []string{"entry.created"}); !errors.Is(err, ErrInvalid) {
			t.Fatalf("non-HTTP webhook accepted: %s", target)
		}
	}
}

func TestFlowHTTPDefaults(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.Method != "POST" || len(body) != 0 {
			t.Errorf("invalid defaults: method=%s body=%q", r.Method, body)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer target.Close()
	service := NewService(nil, nil)
	if err := service.runFlowHTTPRequest(context.Background(), FlowStep{Type: "http_request", Config: map[string]any{"url": target.URL}}, nil); err != nil {
		t.Fatal(err)
	}
}

func checkHistoryPagination(t *testing.T, ctx context.Context, service *Service, flow Flow) {
	t.Helper()
	hook, err := service.CreateWebhook(ctx, "one", CreateWebhookInput{Name: "History", URL: "https://example.com/hook", Events: []string{"entry.created"}, Enabled: false, RetryCount: 1})
	if err != nil {
		t.Fatal(err)
	}
	other, err := service.CreateWebhook(ctx, "one", CreateWebhookInput{Name: "Other", URL: "https://example.com/other", Events: []string{"entry.created"}, Enabled: false, RetryCount: 1})
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.db.ExecContext(ctx, `INSERT INTO webhook_logs(id,space_id,webhook_id,event,status,created_at) SELECT 'page_wh_'||lpad(i::text,3,'0'),'one',$1,'entry.created','success','2026-01-01T00:00:00Z' FROM generate_series(1,137) i;
 `, hook.ID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.db.ExecContext(ctx, `INSERT INTO webhook_logs(id,space_id,webhook_id,event,status) VALUES('other_hook_log','one',$1,'entry.created','success')`, other.ID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.db.ExecContext(ctx, `INSERT INTO flow_runs(id,space_id,flow_id,status,started_at) SELECT 'page_run_'||lpad(i::text,3,'0'),'one',$1,'success','2026-01-01T00:00:00Z' FROM generate_series(1,137) i`, flow.ID)
	if err != nil {
		t.Fatal(err)
	}
	seenLogs, seenRuns := map[string]bool{}, map[string]bool{}
	for page := 1; page <= 6; page++ {
		logs, err := service.ListWebhookLogs(ctx, "one", hook.ID, HistoryQuery{Page: page, Limit: 25})
		if err != nil || logs.Total != 137 || logs.Page != page || logs.Limit != 25 {
			t.Fatalf("delivery page: %#v %v", logs, err)
		}
		for _, log := range logs.Logs {
			if seenLogs[log.ID] || log.WebhookID != hook.ID {
				t.Fatal("overlapping or unscoped deliveries")
			}
			seenLogs[log.ID] = true
		}
		runs, err := service.ListFlowRuns(ctx, "one", flow.ID, HistoryQuery{Page: page, Limit: 25})
		if err != nil || runs.Total != 138 || runs.Page != page || runs.Limit != 25 {
			t.Fatalf("run page: %#v %v", runs, err)
		}
		for _, run := range runs.Runs {
			if seenRuns[run.ID] || run.FlowID != flow.ID {
				t.Fatal("overlapping or unscoped runs")
			}
			seenRuns[run.ID] = true
		}
	}
	if len(seenLogs) != 137 || len(seenRuns) != 138 {
		t.Fatal("history still truncated", len(seenLogs), len(seenRuns))
	}
	logs, err := service.ListWebhookLogs(ctx, "one", hook.ID, HistoryQuery{Page: 999, Limit: 50})
	if err != nil || logs.Page != 3 || len(logs.Logs) != 37 {
		t.Fatal("last delivery page not clamped", err)
	}
	runs, err := service.ListFlowRuns(ctx, "one", flow.ID, HistoryQuery{Page: 999, Limit: 100})
	if err != nil || runs.Page != 2 || len(runs.Runs) != 38 {
		t.Fatal("last run page not clamped", err)
	}
	if _, err = service.ListWebhookLogs(ctx, "two", hook.ID, HistoryQuery{}); !errors.Is(err, ErrNotFound) {
		t.Fatal("cross-space delivery history exposed", err)
	}
	if _, err = service.ListFlowRuns(ctx, "two", flow.ID, HistoryQuery{}); !errors.Is(err, ErrNotFound) {
		t.Fatal("cross-space run history exposed", err)
	}
	if _, err = service.db.ExecContext(ctx, `DELETE FROM webhook_logs WHERE webhook_id=$1`, hook.ID); err != nil {
		t.Fatal(err)
	}
	logs, err = service.ListWebhookLogs(ctx, "one", hook.ID, HistoryQuery{Page: 6, Limit: 25})
	if err != nil || logs.Page != 1 || logs.Total != 0 || len(logs.Logs) != 0 {
		t.Fatal("empty delivery page not clamped", err)
	}
	if _, err = service.db.ExecContext(ctx, `DELETE FROM flow_runs WHERE flow_id=$1`, flow.ID); err != nil {
		t.Fatal(err)
	}
	runs, err = service.ListFlowRuns(ctx, "one", flow.ID, HistoryQuery{Page: 6, Limit: 25})
	if err != nil || runs.Page != 1 || runs.Total != 0 || len(runs.Runs) != 0 {
		t.Fatal("empty run page not clamped", err)
	}
}

// Extension handler defaults must survive normalization of editable fields.
func TestExtensionHTTPActionPreservesDefaults(t *testing.T) {
	var method, header, body string
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method = r.Method
		header = r.Header.Get("X-Extension")
		payload, _ := io.ReadAll(r.Body)
		body = string(payload)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer target.Close()
	definition := extensionspec.ActionType{Key: "custom_request", Handler: "http_request", Defaults: map[string]any{"method": "PUT", "headers": map[string]any{"X-Extension": "{{entry.slug}}"}}, ConfigFields: []extensionspec.SettingField{{Key: "url", Label: "URL", Type: "url", Required: true}, {Key: "body", Label: "Body", Type: "textarea"}}}
	service := NewService(nil, nil)
	err := service.runExtensionFlowStep(context.Background(), "", "", definition, FlowStep{Type: definition.Key, Config: map[string]any{"url": target.URL, "body": "{{entry.slug}}"}}, map[string]any{"entry": map[string]any{"slug": "example"}})
	if err != nil {
		t.Fatal(err)
	}
	if method != "PUT" || header != "example" || body != "example" {
		t.Fatalf("lost defaults/interpolation: %s %q %q", method, header, body)
	}
}
