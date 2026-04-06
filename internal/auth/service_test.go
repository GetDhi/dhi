package auth

import (
	"testing"
	"time"
)

func TestDescribeDevice(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"": "Unknown device",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 Chrome/123.0.0.0 Safari/537.36": "macOS",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:124.0) Gecko/20100101 Firefox/124.0":                  "Windows",
		"Mozilla/5.0 (iPhone; CPU iPhone OS 17_3 like Mac OS X) AppleWebKit/605.1.15 Version/17.3 Mobile":   "iPhone",
		"Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 Chrome/122.0.0.0 Mobile Safari/537.36": "Android device",
	}

	for userAgent, want := range cases {
		if got := describeDevice(userAgent); got != want {
			t.Fatalf("describeDevice(%q) = %q, want %q", userAgent, got, want)
		}
	}
}

func TestDescribeBrowser(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"": "Unknown browser",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 Chrome/123.0.0.0 Safari/537.36":         "Google Chrome",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:124.0) Gecko/20100101 Firefox/124.0":                          "Mozilla Firefox",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 Version/17.3 Safari/605.1.15":         "Safari",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/122.0.0.0 Safari/537.36 Edg/122.0.0.0": "Microsoft Edge",
	}

	for userAgent, want := range cases {
		if got := describeBrowser(userAgent); got != want {
			t.Fatalf("describeBrowser(%q) = %q, want %q", userAgent, got, want)
		}
	}
}

func TestEncryptDecryptString(t *testing.T) {
	t.Parallel()

	service := &Service{appKey: "test-secret-key"}
	encrypted, err := service.encryptString("hello-world")
	if err != nil {
		t.Fatalf("encryptString: %v", err)
	}
	if encrypted == "hello-world" {
		t.Fatal("expected ciphertext to differ from plaintext")
	}
	decrypted, err := service.decryptString(encrypted)
	if err != nil {
		t.Fatalf("decryptString: %v", err)
	}
	if decrypted != "hello-world" {
		t.Fatalf("got %q", decrypted)
	}
}

func TestGenerateAndVerifyTOTP(t *testing.T) {
	t.Parallel()

	secret := "JBSWY3DPEHPK3PXP"
	now := time.Unix(1712332800, 0).UTC()
	code := generateTOTP(secret, now)
	if len(code) != 6 {
		t.Fatalf("expected 6-digit code, got %q", code)
	}
	if !verifyTOTP(secret, code, now) {
		t.Fatal("expected generated code to verify")
	}
	if verifyTOTP(secret, "000000", now) {
		t.Fatal("expected incorrect code to fail")
	}
}

func TestValidateMFAWithBackupConsumesBackupCode(t *testing.T) {
	t.Parallel()

	backupCode := "ABCD-EF12-3456"
	hashes := []string{hashBackupCode(backupCode), hashBackupCode("1111-2222-3333")}
	remaining, err := validateMFAWithBackup("JBSWY3DPEHPK3PXP", hashes, backupCode, time.Now().UTC())
	if err != nil {
		t.Fatalf("validateMFAWithBackup: %v", err)
	}
	if len(remaining) != 1 {
		t.Fatalf("expected one remaining backup hash, got %d", len(remaining))
	}
	if remaining[0] != hashes[1] {
		t.Fatalf("unexpected remaining hash set: %#v", remaining)
	}
}

func TestMembershipRequiresMFA(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		role          string
		mode          MFARequirementMode
		requiredRoles []string
		override      MemberMFAOverride
		want          bool
	}{
		{name: "optional", role: "editor", mode: MFARequirementOptional, want: false},
		{name: "all members", role: "viewer", mode: MFARequirementAllMembers, want: true},
		{name: "admins and above owner", role: "owner", mode: MFARequirementAdminsAndAbove, want: true},
		{name: "admins and above viewer", role: "viewer", mode: MFARequirementAdminsAndAbove, want: false},
		{name: "selected role", role: "editor", mode: MFARequirementSelectedRoles, requiredRoles: []string{"editor"}, want: true},
		{name: "required override", role: "viewer", mode: MFARequirementOptional, override: MemberMFAOverrideRequired, want: true},
		{name: "not required override", role: "editor", mode: MFARequirementAllMembers, override: MemberMFAOverrideNotRequired, want: false},
		{name: "owner exemption ignored", role: "owner", mode: MFARequirementAllMembers, override: MemberMFAOverrideNotRequired, want: true},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			got := membershipRequiresMFA(test.role, test.mode, test.requiredRoles, test.override)
			if got != test.want {
				t.Fatalf("membershipRequiresMFA() = %v, want %v", got, test.want)
			}
		})
	}
}
