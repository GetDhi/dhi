package auth

import "testing"

func TestPasswordHasherHashAndVerify(t *testing.T) {
	t.Parallel()

	hasher := NewPasswordHasher()
	hash, algo, err := hasher.Hash("correct horse battery staple")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	if algo != passwordAlgorithm {
		t.Fatalf("expected algo %q, got %q", passwordAlgorithm, algo)
	}

	match, needsRehash, err := hasher.Verify("correct horse battery staple", hash)
	if err != nil {
		t.Fatalf("verify password: %v", err)
	}
	if !match {
		t.Fatal("expected password to match")
	}
	if needsRehash {
		t.Fatal("expected fresh hash to not need rehash")
	}
}

func TestPasswordHasherRejectsWrongPassword(t *testing.T) {
	t.Parallel()

	hasher := NewPasswordHasher()
	hash, _, err := hasher.Hash("correct horse battery staple")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	match, _, err := hasher.Verify("wrong password", hash)
	if err != nil {
		t.Fatalf("verify password: %v", err)
	}
	if match {
		t.Fatal("expected wrong password to fail")
	}
}
