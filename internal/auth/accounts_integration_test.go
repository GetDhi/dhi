package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"dhi/internal/config"
	"dhi/internal/database"
	"dhi/internal/schema"
)

func accountTestService(t *testing.T) (*Service, context.Context, User, string) {
	t.Helper()
	dsn := os.Getenv("DHI_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set DHI_TEST_DATABASE_URL for isolated-schema PostgreSQL coverage")
	}
	ctx := context.Background()
	db, err := database.Open(ctx, config.DatabaseConfig{URL: dsn, MaxOpenConns: 2})
	if err != nil {
		t.Fatal(err)
	}
	ns := fmt.Sprintf("accounts_%d", time.Now().UnixNano())
	if _, err = db.ExecContext(ctx, "CREATE SCHEMA "+ns); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.ExecContext(context.Background(), "DROP SCHEMA "+ns+" CASCADE"); db.Close() })
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("search_path", ns)
	u.RawQuery = q.Encode()
	isolated, err := database.Open(ctx, config.DatabaseConfig{URL: u.String(), MaxOpenConns: 8})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { isolated.Close() })
	if err = database.RunMigrations(ctx, isolated); err != nil {
		t.Fatal(err)
	}
	if _, err = isolated.ExecContext(ctx, `DELETE FROM organizations`); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default().Auth
	cfg.SharedAdminURL = "http://localhost:8090/cms/"
	s := NewService(isolated, cfg, "development", "account-test-secret")
	owner, token, err := s.CreateInitialUser(ctx, SetupInput{Email: "same@example.com", Name: "Owner", Password: "original-password123", OrganizationName: "A", OrganizationSlug: "a"}, httptest.NewRequest("POST", "http://localhost:8090/api/v1/auth/setup", nil))
	if err != nil {
		t.Fatal(err)
	}
	return s, ctx, owner, token
}

func loginAccount(t *testing.T, s *Service, ctx context.Context, slug, password string) (User, string, error) {
	t.Helper()
	r := httptest.NewRequest("POST", "http://localhost:8090/api/v1/auth/login", nil)
	return s.Login(ctx, LoginInput{Email: "same@example.com", Password: password, OrganizationSlug: slug}, r)
}
func addCookies(r *http.Request, jar map[string]*http.Cookie) {
	for _, c := range jar {
		r.AddCookie(c)
	}
}
func saveCookies(jar map[string]*http.Cookie, rec *httptest.ResponseRecorder) {
	for _, c := range rec.Result().Cookies() {
		if c.MaxAge < 0 {
			delete(jar, c.Name)
		} else {
			jar[c.Name] = c
		}
	}
}

func TestIndependentOrganizationAccountsAndSwitching(t *testing.T) {
	s, ctx, a, tokenA := accountTestService(t)
	r := httptest.NewRequest("POST", "http://localhost:8090/api/v1/auth/organizations", nil)
	if _, _, err := s.CreateOrganizationFromCurrentUser(ctx, tokenA, CreateOrganizationInput{Name: "Missing", Slug: "missing"}, r); err == nil {
		t.Fatal("missing password accepted")
	}
	b, tokenB, err := s.CreateOrganizationFromCurrentUser(ctx, tokenA, CreateOrganizationInput{Name: "B", Slug: "b", Password: "different-password123"}, r)
	if err != nil {
		t.Fatal(err)
	}
	if a.ID == b.ID || a.Email != b.Email {
		t.Fatal("expected independent accounts sharing an email")
	}
	if _, _, err = loginAccount(t, s, ctx, "b", "original-password123"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("source password worked in B: %v", err)
	}
	if _, _, err = loginAccount(t, s, ctx, "a", "original-password123"); err != nil {
		t.Fatal(err)
	}
	if _, _, err = loginAccount(t, s, ctx, "b", "different-password123"); err != nil {
		t.Fatal(err)
	}
	jar := map[string]*http.Cookie{}
	rec := httptest.NewRecorder()
	if err = s.SetSessionCookies(rec, r, s.SessionCookie(tokenA)); err != nil {
		t.Fatal(err)
	}
	saveCookies(jar, rec)
	r = httptest.NewRequest("POST", "http://localhost:8090/api/v1/auth/login", nil)
	addCookies(r, jar)
	rec = httptest.NewRecorder()
	if err = s.SetSessionCookies(rec, r, s.SessionCookie(tokenB)); err != nil {
		t.Fatal(err)
	}
	saveCookies(jar, rec)
	if _, err = s.CurrentUser(ctx, tokenA); err != nil {
		t.Fatal("adding B revoked A", err)
	}
	r = httptest.NewRequest("POST", "http://localhost:8090/api/v1/auth/accounts/switch", nil)
	addCookies(r, jar)
	accounts, err := s.RememberedAccounts(r)
	if err != nil || len(accounts) != 2 {
		t.Fatalf("accounts: %+v %v", accounts, err)
	}
	rec = httptest.NewRecorder()
	current, err := s.SwitchAccount(rec, r, a.ID)
	if err != nil || current.ID != a.ID {
		t.Fatal("switch failed", err)
	}
	saveCookies(jar, rec)
	if _, err = s.SwitchAccount(httptest.NewRecorder(), r, "someone-else"); !errors.Is(err, ErrUnauthorized) {
		t.Fatal("unremembered account allowed")
	}
	r = httptest.NewRequest("POST", "http://localhost:8090/api/v1/auth/logout", nil)
	addCookies(r, jar)
	rec = httptest.NewRecorder()
	if err = s.LogoutAccounts(rec, r, false); err != nil {
		t.Fatal(err)
	}
	saveCookies(jar, rec)
	if _, err = s.CurrentUser(ctx, tokenA); !errors.Is(err, ErrUnauthorized) {
		t.Fatal("signed-out session remained valid")
	}
	if _, err = s.CurrentUser(ctx, tokenB); err != nil {
		t.Fatal("sign-out of A revoked B", err)
	}
	r = httptest.NewRequest("POST", "http://localhost:8090/api/v1/auth/logout-all", nil)
	addCookies(r, jar)
	if err = s.LogoutAccounts(httptest.NewRecorder(), r, true); err != nil {
		t.Fatal(err)
	}
	if _, err = s.CurrentUser(ctx, tokenB); !errors.Is(err, ErrUnauthorized) {
		t.Fatal("sign-out all left B valid")
	}
}

func TestDuplicatedMembersRequireInvitation(t *testing.T) {
	s, ctx, owner, token := accountTestService(t)
	sp, err := schema.NewService(s.db).CreateSpace(ctx, owner.ID, schema.CreateSpaceInput{Name: "Site", Slug: "site", Template: "blog"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO users(id,organization_id,email,name,password_hash,password_algo) VALUES('editor',$1,'editor@example.com','Editor','irrelevant','irrelevant');`, owner.Organization.ID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO space_members(user_id,space_id,role) VALUES('editor',$1,'editor')`, sp.ID)
	if err != nil {
		t.Fatal(err)
	}
	copy, copyToken, err := s.DuplicateOrganization(ctx, token, DuplicateOrganizationInput{Name: "Copy", Slug: "copy", Password: "copy-password123", IncludeSpaces: true, IncludeMembers: true}, httptest.NewRequest("POST", "http://localhost:8090/api/v1/auth/organization/duplicate", nil))
	if err != nil {
		t.Fatal(err)
	}
	pending, err := s.PendingInvitations(ctx, copyToken)
	if err != nil || len(pending) != 1 || len(pending[0].Spaces) != 1 {
		t.Fatalf("pending: %+v %v", pending, err)
	}
	var hash string
	if err = s.db.QueryRowContext(ctx, `SELECT password_hash FROM users WHERE id=$1`, pending[0].UserID).Scan(&hash); err != nil || hash != "" {
		t.Fatal("pending account has credentials", err)
	}
	_, err = s.resolveOAuthLoginUser(ctx, copy.Organization.ID, "google", oauthIdentity{ProviderUserID: "editor", Email: "editor@example.com", EmailVerified: true})
	if err == nil {
		t.Fatal("OAuth bypassed pending invitation")
	}
	_, _, first, err := s.IssueInvitation(ctx, copyToken, pending[0].UserID)
	if err != nil {
		t.Fatal(err)
	}
	_, _, second, err := s.IssueInvitation(ctx, copyToken, pending[0].UserID)
	if err != nil {
		t.Fatal(err)
	}
	rawToken := func(link string) string {
		u, _ := url.Parse(link)
		return strings.TrimPrefix(u.Path, "/cms/accept-invitation/")
	}
	if _, err = s.InvitationDetails(ctx, rawToken(first)); !errors.Is(err, ErrUnauthorized) {
		t.Fatal("resend did not expire prior invitation")
	}
	if err = s.AcceptInvitation(ctx, rawToken(second), "accepted-password123"); err != nil {
		t.Fatal(err)
	}
	if err = s.AcceptInvitation(ctx, rawToken(second), "replacement-password123"); !errors.Is(err, ErrUnauthorized) {
		t.Fatal("invitation reused")
	}
	user, _, err := s.Login(ctx, LoginInput{Email: "editor@example.com", Password: "accepted-password123", OrganizationSlug: "copy"}, httptest.NewRequest("POST", "http://localhost:8090/", nil))
	if err != nil {
		t.Fatal(err)
	}
	if user.Organization.ID != copy.Organization.ID {
		t.Fatal("wrong account")
	}
	var role string
	if err = s.db.QueryRowContext(ctx, `SELECT role FROM space_members WHERE user_id=$1`, user.ID).Scan(&role); err != nil || role != "editor" {
		t.Fatal("membership not preserved", role, err)
	}
}

func TestOrganizationAddressBoundaries(t *testing.T) {
	s, ctx, a, tokenA := accountTestService(t)
	b, tokenB, err := s.CreateOrganizationFromCurrentUser(ctx, tokenA, CreateOrganizationInput{Name: "B", Slug: "b", Password: "different-password123"}, httptest.NewRequest("POST", "http://localhost:8090/", nil))
	if err != nil {
		t.Fatal(err)
	}
	settings, err := s.SetAdminAddress(ctx, tokenA, "https://a.example/cp/")
	if err != nil {
		t.Fatal(err)
	}
	s.lookupTXT = func(context.Context, string) ([]string, error) { return []string{"wrong"}, nil }
	if _, err = s.VerifyAdminAddress(ctx, tokenA); err == nil {
		t.Fatal("activated without matching DNS proof")
	}
	s.lookupTXT = func(context.Context, string) ([]string, error) { return []string{settings.VerificationValue}, nil }
	if _, err = s.VerifyAdminAddress(ctx, tokenA); err != nil {
		t.Fatal(err)
	}
	if _, err = s.SetAdminAddress(ctx, tokenB, "https://a.example/other/"); err == nil {
		t.Fatal("hostname reused across organizations")
	}
	if _, err = s.SetAdminAddress(ctx, tokenB, "http://localhost:8090/cp/"); err == nil {
		t.Fatal("shared host assigned to organization")
	}
	var bound context.Context
	handler := s.AddressMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bound = r.Context()
		a := AddressFromContext(bound)
		if a.Shared || a.Organization == nil || a.BasePath != "/cp" {
			t.Fatalf("wrong scope %+v", a)
		}
	}))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "https://a.example/api/v1/auth/me", nil))
	if rec.Code != 200 {
		t.Fatal(rec.Code, rec.Body.String())
	}
	saved, err := s.rememberedCookie(bound, tokenA, a.ID)
	if err != nil || !saved.Secure {
		t.Fatal("HTTPS remembered cookie lost Secure", err)
	}
	if _, err = s.CurrentUser(bound, tokenA); err != nil {
		t.Fatal("own session rejected", err)
	}
	if _, err = s.CurrentUser(bound, tokenB); !errors.Is(err, ErrUnauthorized) {
		t.Fatal("foreign session accepted", err)
	}
	if _, err = s.resolveOrganizationForRequest(bound, httptest.NewRequest("POST", "https://a.example/", nil), b.Organization.Slug); !errors.Is(err, ErrUnauthorized) {
		t.Fatal("foreign organization hint accepted")
	}
	if _, err = s.SwitchAccount(httptest.NewRecorder(), httptest.NewRequest("POST", "https://a.example/", nil).WithContext(bound), a.ID); !errors.Is(err, ErrUnauthorized) {
		t.Fatal("switch allowed on bound host")
	}
	if _, err = s.CreatePasswordResetToken(bound, ForgotPasswordInput{Email: b.Email, OrganizationSlug: "b"}); !errors.Is(err, ErrUnauthorized) {
		t.Fatal("foreign recovery accepted")
	}
	reset, err := s.CreatePasswordResetToken(ctx, ForgotPasswordInput{Email: b.Email, OrganizationSlug: "b"})
	if err != nil {
		t.Fatal(err)
	}
	if err = s.ResetPassword(bound, ResetPasswordInput{Token: reset, NewPassword: "reset-password123"}); !errors.Is(err, ErrUnauthorized) {
		t.Fatal("foreign reset token accepted")
	}
	rec = httptest.NewRecorder()
	s.AddressMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Fatal("unconfigured host reached auth") })).ServeHTTP(rec, httptest.NewRequest("GET", "https://unknown.example/api/v1/auth/me", nil))
	if rec.Code != 403 {
		t.Fatal(rec.Code)
	}
	// A pending replacement must not disable the working address.
	if _, err = s.SetAdminAddress(ctx, tokenA, "https://new-a.example/admin/"); err != nil {
		t.Fatal(err)
	}
	current, err := s.AdminAddressSettings(ctx, tokenA)
	if err != nil || current.URL != "https://a.example/cp/" {
		t.Fatal("replacement removed working address", current, err)
	}
}

func TestParseAdminAddresses(t *testing.T) {
	for _, raw := range []string{"https://admin.example/", "https://example/cp/", "http://localhost:8080/admin/"} {
		if _, err := ParseAdminURL(raw); err != nil {
			t.Errorf("%s: %v", raw, err)
		}
	}
	for _, raw := range []string{"http://example/cp", "https://example/api/", "https://example/admin?org=b", "https://user:pass@example/", "https://example/a/../b", "https://example//cp", "//example/admin", "https://example/%2fadmin"} {
		if _, err := ParseAdminURL(raw); err == nil {
			t.Errorf("accepted %s", raw)
		}
	}
}

func TestScopedAuthenticationTokensAndRecovery(t *testing.T) {
	s, ctx, a, tokenA := accountTestService(t)
	b, tokenB, err := s.CreateOrganizationFromCurrentUser(ctx, tokenA, CreateOrganizationInput{Name: "B", Slug: "b", Password: "different-password123"}, httptest.NewRequest("POST", "http://localhost:8090/", nil))
	if err != nil {
		t.Fatal(err)
	}
	bound := context.WithValue(ctx, addressKey{}, AdminAddress{BasePath: "/cp", Origin: "https://a.example", Organization: &a.Organization})
	if _, err = s.CurrentSessionPrincipal(bound, tokenB); !errors.Is(err, ErrUnauthorized) {
		t.Fatal("foreign principal accepted")
	}
	// A failed callback must not consume the legitimate state's single use.
	_, err = s.db.ExecContext(ctx, `INSERT INTO oauth_states(id,organization_id,provider,token_hash,flow,code_verifier,redirect_path,expires_at,callback_origin) VALUES('test-state',$1,'google',$2,'login','verifier','/cms/',NOW()+INTERVAL '10 minutes','https://shared.example')`, b.Organization.ID, hashToken("state-secret"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.consumeOAuthState(ctx, "google", "state-secret", "https://wrong.example"); !errors.Is(err, ErrUnauthorized) {
		t.Fatal("callback accepted wrong origin")
	}
	if _, err = s.consumeOAuthState(bound, "google", "state-secret", "https://shared.example"); !errors.Is(err, ErrUnauthorized) {
		t.Fatal("callback accepted wrong organization")
	}
	if _, err = s.consumeOAuthState(ctx, "google", "state-secret", "https://shared.example"); err != nil {
		t.Fatal("legitimate callback failed", err)
	}
	if _, err = s.consumeOAuthState(ctx, "google", "state-secret", "https://shared.example"); !errors.Is(err, ErrUnauthorized) {
		t.Fatal("OAuth state reused")
	}
	enrollment, err := s.createMFAEnrollmentToken(ctx, b.ID, "/cms/")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.loadEnrollmentUser(bound, enrollment); !errors.Is(err, ErrUnauthorized) {
		t.Fatal("foreign MFA enrollment accepted")
	}
	magic, err := s.CreateMagicLinkToken(ctx, MagicLinkInput{Email: b.Email, OrganizationSlug: "b"})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = s.VerifyMagicLink(bound, magic, httptest.NewRequest("GET", "https://a.example/", nil)); !errors.Is(err, ErrUnauthorized) {
		t.Fatal("foreign magic link accepted")
	}
	reset, err := s.CreatePasswordResetToken(ctx, ForgotPasswordInput{Email: b.Email, OrganizationSlug: "b"})
	if err != nil {
		t.Fatal(err)
	}
	info, err := s.PasswordResetDetails(ctx, reset)
	if err != nil || info.Organization.ID != b.Organization.ID {
		t.Fatal("reset account not identified", err)
	}
	if _, err = s.PasswordResetDetails(bound, reset); !errors.Is(err, ErrUnauthorized) {
		t.Fatal("foreign reset details accepted")
	}
	if err = s.ResetPassword(ctx, ResetPasswordInput{Token: reset, NewPassword: "new-password123"}); err != nil {
		t.Fatal(err)
	}
	if err = s.ResetPassword(ctx, ResetPasswordInput{Token: reset, NewPassword: "replay-password123"}); !errors.Is(err, ErrUnauthorized) {
		t.Fatal("reset token reused")
	}
	if _, err = s.CurrentUser(ctx, tokenB); !errors.Is(err, ErrUnauthorized) {
		t.Fatal("password reset left target session active")
	}
	if _, err = s.CurrentUser(ctx, tokenA); err != nil {
		t.Fatal("password reset revoked another organization", err)
	}
	if _, _, err = loginAccount(t, s, ctx, "b", "new-password123"); err != nil {
		t.Fatal("new password failed", err)
	}
	if _, _, err = loginAccount(t, s, ctx, "a", "original-password123"); err != nil {
		t.Fatal("original organization's password changed", err)
	}
}

func TestCopiedOwnerMustEnrollBeforeSessionActivation(t *testing.T) {
	s, ctx, owner, token := accountTestService(t)
	sp, err := schema.NewService(s.db).CreateSpace(ctx, owner.ID, schema.CreateSpaceInput{Name: "Protected", Slug: "protected", Template: "blog"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `INSERT INTO space_auth_policies(space_id,mfa_mode,required_roles,updated_at) VALUES($1,'all_members','[]',NOW())`, sp.ID); err != nil {
		t.Fatal(err)
	}
	copy, copyToken, err := s.DuplicateOrganization(ctx, token, DuplicateOrganizationInput{Name: "Protected Copy", Slug: "protected-copy", Password: "CopyPassword123!", IncludeSpaces: true}, httptest.NewRequest("POST", "http://localhost:8090/", nil))
	if err != nil {
		t.Fatal(err)
	}
	enrollment, err := s.PrepareOrganizationEnrollment(ctx, copy.ID, copyToken)
	if err != nil || enrollment == "" {
		t.Fatal("copied requirement bypassed", err)
	}
	if _, err = s.CurrentUser(ctx, copyToken); !errors.Is(err, ErrUnauthorized) {
		t.Fatal("unenrolled owner session remained valid")
	}
	pending, err := s.loadEnrollmentUser(ctx, enrollment)
	if err != nil || pending.User.ID != copy.ID {
		t.Fatal("wrong enrollment account", err)
	}
	setup, err := s.BeginMFASetup(ctx, token, enrollment)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(setup.OTPAuthURL, "Protected%20Copy") {
		t.Fatal("authenticator label does not identify organization")
	}
	activated, newToken, redirect, err := s.EnableMFA(ctx, token, MFAEnableInput{SetupToken: setup.SetupToken, EnrollmentToken: enrollment, Code: generateTOTP(setup.Secret, time.Now().UTC())})
	if err != nil || !activated.MFAEnabled || activated.Organization.ID != copy.Organization.ID || redirect != "/admin/" {
		t.Fatal("MFA activation lost account context", activated.Organization, redirect, err)
	}
	if _, err = s.CurrentUser(ctx, newToken); err != nil {
		t.Fatal("enrolled account could not access its session", err)
	}
	if _, err = s.CurrentUser(ctx, token); err != nil {
		t.Fatal("creator was signed out", err)
	}
}
