package auth

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type OAuthProviderConfig struct {
	Provider        string    `json:"provider"`
	Label           string    `json:"label"`
	Enabled         bool      `json:"enabled"`
	ClientID        string    `json:"client_id"`
	ClientSecretSet bool      `json:"client_secret_set"`
	CallbackURL     string    `json:"callback_url"`
	IssuerURL       string    `json:"issuer_url,omitempty"`
	DiscoveryURL    string    `json:"discovery_url,omitempty"`
	SupportsOIDC    bool      `json:"supports_oidc"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type UpdateOAuthProviderInput struct {
	Enabled      bool   `json:"enabled"`
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	IssuerURL    string `json:"issuer_url"`
	DiscoveryURL string `json:"discovery_url"`
}

type LinkedOAuthAccount struct {
	Provider   string     `json:"provider"`
	Label      string     `json:"label"`
	Email      string     `json:"email"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
}

type OAuthCallbackResult struct {
	User         *User
	SessionToken string
	RedirectPath string
}

type oauthProviderDefinition struct {
	Provider     string
	Label        string
	SupportsOIDC bool
}

var supportedOAuthProviders = []oauthProviderDefinition{
	{Provider: "google", Label: "Google", SupportsOIDC: false},
	{Provider: "github", Label: "GitHub", SupportsOIDC: false},
	{Provider: "oidc", Label: "Custom OIDC", SupportsOIDC: true},
}

func (s *Service) ListOAuthProviders(ctx context.Context, organizationID, baseURL string) ([]OAuthProviderConfig, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT provider, enabled, client_id, client_secret_ciphertext, issuer_url, discovery_url, updated_at
FROM oauth_providers
WHERE organization_id = $1;
`, organizationID)
	if err != nil {
		return nil, fmt.Errorf("list oauth providers: %w", err)
	}
	defer rows.Close()

	stored := map[string]OAuthProviderConfig{}
	for rows.Next() {
		var item OAuthProviderConfig
		var secretCiphertext string
		if err := rows.Scan(
			&item.Provider,
			&item.Enabled,
			&item.ClientID,
			&secretCiphertext,
			&item.IssuerURL,
			&item.DiscoveryURL,
			&item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan oauth provider: %w", err)
		}
		item.ClientSecretSet = strings.TrimSpace(secretCiphertext) != ""
		stored[item.Provider] = item
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate oauth providers: %w", err)
	}

	out := make([]OAuthProviderConfig, 0, len(supportedOAuthProviders))
	for _, def := range supportedOAuthProviders {
		item := stored[def.Provider]
		item.Provider = def.Provider
		item.Label = def.Label
		item.SupportsOIDC = def.SupportsOIDC
		item.CallbackURL = buildOAuthCallbackURL(baseURL, def.Provider)
		out = append(out, item)
	}
	return out, nil
}

func (s *Service) UpdateOAuthProvider(ctx context.Context, organizationID, provider string, input UpdateOAuthProviderInput, baseURL string) (OAuthProviderConfig, error) {
	def, ok := oauthProviderByName(provider)
	if !ok {
		return OAuthProviderConfig{}, errors.New("unsupported oauth provider")
	}

	clientID := strings.TrimSpace(input.ClientID)
	issuerURL := strings.TrimSpace(input.IssuerURL)
	discoveryURL := strings.TrimSpace(input.DiscoveryURL)

	if input.Enabled && clientID == "" {
		return OAuthProviderConfig{}, errors.New("client id is required when enabling a provider")
	}
	if def.SupportsOIDC && input.Enabled && issuerURL == "" {
		return OAuthProviderConfig{}, errors.New("issuer url is required when enabling the oidc provider")
	}

	currentSecret, err := s.loadOAuthProviderSecret(ctx, organizationID, def.Provider)
	if err != nil {
		return OAuthProviderConfig{}, err
	}
	nextSecret := currentSecret
	if strings.TrimSpace(input.ClientSecret) != "" {
		nextSecret, err = s.encryptString(strings.TrimSpace(input.ClientSecret))
		if err != nil {
			return OAuthProviderConfig{}, err
		}
	}
	if input.Enabled && strings.TrimSpace(nextSecret) == "" {
		return OAuthProviderConfig{}, errors.New("client secret is required when enabling a provider")
	}

	_, err = s.db.ExecContext(ctx, `
INSERT INTO oauth_providers (organization_id, provider, enabled, client_id, client_secret_ciphertext, issuer_url, discovery_url, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
ON CONFLICT (organization_id, provider) DO UPDATE
SET enabled = EXCLUDED.enabled,
    client_id = EXCLUDED.client_id,
    client_secret_ciphertext = EXCLUDED.client_secret_ciphertext,
    issuer_url = EXCLUDED.issuer_url,
    discovery_url = EXCLUDED.discovery_url,
    updated_at = NOW();
`, organizationID, def.Provider, input.Enabled, clientID, nextSecret, issuerURL, discoveryURL)
	if err != nil {
		return OAuthProviderConfig{}, fmt.Errorf("update oauth provider: %w", err)
	}

	providers, err := s.ListOAuthProviders(ctx, organizationID, baseURL)
	if err != nil {
		return OAuthProviderConfig{}, err
	}
	for _, item := range providers {
		if item.Provider == def.Provider {
			return item, nil
		}
	}
	return OAuthProviderConfig{}, errors.New("updated oauth provider not found")
}

func (s *Service) ListEnabledOAuthProviders(ctx context.Context, organizationID, baseURL string) ([]OAuthProviderConfig, error) {
	providers, err := s.ListOAuthProviders(ctx, organizationID, baseURL)
	if err != nil {
		return nil, err
	}
	out := make([]OAuthProviderConfig, 0, len(providers))
	for _, provider := range providers {
		if provider.Enabled {
			out = append(out, provider)
		}
	}
	return out, nil
}

func (s *Service) loadOAuthProviderSecret(ctx context.Context, organizationID, provider string) (string, error) {
	var secret string
	err := s.db.QueryRowContext(ctx, `
SELECT client_secret_ciphertext
FROM oauth_providers
WHERE organization_id = $1 AND provider = $2;
`, organizationID, provider).Scan(&secret)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("load oauth provider secret: %w", err)
	}
	return secret, nil
}

func oauthProviderByName(name string) (oauthProviderDefinition, bool) {
	for _, provider := range supportedOAuthProviders {
		if provider.Provider == name {
			return provider, true
		}
	}
	return oauthProviderDefinition{}, false
}

func buildOAuthCallbackURL(baseURL, provider string) string {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if base == "" {
		return "/api/v1/auth/oauth/" + provider + "/callback"
	}
	return base + "/api/v1/auth/oauth/" + provider + "/callback"
}

type oauthProviderRuntime struct {
	Config            OAuthProviderConfig
	ClientSecret      string
	AuthorizeEndpoint string
	TokenEndpoint     string
	UserInfoEndpoint  string
	Scopes            []string
}

type oauthDiscoveryDocument struct {
	AuthorizationEndpoint string `json:"authorization_endpoint"`
	TokenEndpoint         string `json:"token_endpoint"`
	UserinfoEndpoint      string `json:"userinfo_endpoint"`
}

type oauthStateRecord struct {
	ID             string
	OrganizationID string
	Provider       string
	Flow           string
	UserID         string
	CodeVerifier   string
	RedirectPath   string
}

type oauthIdentity struct {
	ProviderUserID string
	Email          string
	EmailVerified  bool
	Name           string
}

func (s *Service) ListLinkedOAuthAccounts(ctx context.Context, token string) ([]LinkedOAuthAccount, error) {
	user, err := s.CurrentUser(ctx, token)
	if err != nil {
		return nil, err
	}

	rows, err := s.db.QueryContext(ctx, `
SELECT provider, email, created_at, last_used_at
FROM oauth_accounts
WHERE user_id = $1
ORDER BY created_at ASC;
`, user.ID)
	if err != nil {
		return nil, fmt.Errorf("list linked oauth accounts: %w", err)
	}
	defer rows.Close()

	accounts := make([]LinkedOAuthAccount, 0)
	for rows.Next() {
		var account LinkedOAuthAccount
		if err := rows.Scan(&account.Provider, &account.Email, &account.CreatedAt, &account.LastUsedAt); err != nil {
			return nil, fmt.Errorf("scan linked oauth account: %w", err)
		}
		if def, ok := oauthProviderByName(account.Provider); ok {
			account.Label = def.Label
		} else {
			account.Label = account.Provider
		}
		accounts = append(accounts, account)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate linked oauth accounts: %w", err)
	}
	return accounts, nil
}

func (s *Service) UnlinkOAuthAccount(ctx context.Context, token, provider string) error {
	user, err := s.CurrentUser(ctx, token)
	if err != nil {
		return err
	}
	provider = strings.TrimSpace(provider)
	if _, ok := oauthProviderByName(provider); !ok {
		return errors.New("unsupported oauth provider")
	}
	result, err := s.db.ExecContext(ctx, `
DELETE FROM oauth_accounts
WHERE user_id = $1 AND provider = $2;
`, user.ID, provider)
	if err != nil {
		return fmt.Errorf("unlink oauth account: %w", err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return ErrUnauthorized
	}
	return nil
}

func (s *Service) StartOAuthFlow(ctx context.Context, organizationID, provider, flow, token, baseURL string) (string, error) {
	if err := CheckOrganization(ctx, organizationID); err != nil {
		return "", err
	}
	runtime, err := s.loadOAuthProviderRuntime(ctx, organizationID, provider, baseURL)
	if err != nil {
		return "", err
	}
	flow = strings.TrimSpace(flow)
	if flow == "" {
		flow = "login"
	}
	if flow != "login" && flow != "link" {
		return "", errors.New("unsupported oauth flow")
	}

	var userID string
	redirectPath := AdminPath(ctx, "")
	if flow == "link" {
		user, err := s.CurrentUser(ctx, token)
		if err != nil {
			return "", err
		}
		if user.Organization.ID != organizationID {
			return "", ErrUnauthorized
		}
		userID = user.ID
		redirectPath = AdminPath(ctx, "settings/security?tab=oauth")
	}

	stateToken, err := randomToken()
	if err != nil {
		return "", err
	}
	stateID, err := randomID("oas")
	if err != nil {
		return "", err
	}
	codeVerifier, err := randomToken()
	if err != nil {
		return "", err
	}
	codeChallenge := pkceChallenge(codeVerifier)

	_, err = s.db.ExecContext(ctx, `
INSERT INTO oauth_states (id, organization_id, provider, token_hash, flow, user_id, code_verifier, redirect_path, expires_at, callback_origin)
VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), $7, $8, $9, $10);
`, stateID, organizationID, provider, hashToken(stateToken), flow, userID, codeVerifier, redirectPath, time.Now().UTC().Add(10*time.Minute), baseURL)
	if err != nil {
		return "", fmt.Errorf("insert oauth state: %w", err)
	}

	values := url.Values{}
	values.Set("client_id", runtime.Config.ClientID)
	values.Set("redirect_uri", runtime.Config.CallbackURL)
	values.Set("response_type", "code")
	values.Set("scope", strings.Join(runtime.Scopes, " "))
	values.Set("state", stateToken)
	if provider != "github" {
		values.Set("code_challenge", codeChallenge)
		values.Set("code_challenge_method", "S256")
	}

	return runtime.AuthorizeEndpoint + "?" + values.Encode(), nil
}

func pkceChallenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func (s *Service) CompleteOAuthFlow(ctx context.Context, provider, stateToken, code, baseURL string, r *http.Request) (OAuthCallbackResult, error) {
	record, err := s.consumeOAuthState(ctx, provider, stateToken, baseURL)
	if err != nil {
		return OAuthCallbackResult{}, err
	}

	runtime, err := s.loadOAuthProviderRuntime(ctx, record.OrganizationID, provider, baseURL)
	if err != nil {
		return OAuthCallbackResult{}, err
	}
	accessToken, err := exchangeOAuthCode(runtime, code, record.CodeVerifier)
	if err != nil {
		return OAuthCallbackResult{}, err
	}
	identity, err := fetchOAuthIdentity(runtime, accessToken)
	if err != nil {
		return OAuthCallbackResult{}, err
	}

	switch record.Flow {
	case "link":
		if record.UserID == "" {
			return OAuthCallbackResult{}, errors.New("missing user for oauth link flow")
		}
		if err := s.linkOAuthIdentity(ctx, record.UserID, provider, identity); err != nil {
			return OAuthCallbackResult{}, err
		}
		return OAuthCallbackResult{RedirectPath: record.RedirectPath + "&linked=" + provider}, nil
	case "login":
		user, err := s.resolveOAuthLoginUser(ctx, record.OrganizationID, provider, identity)
		if err != nil {
			return OAuthCallbackResult{}, err
		}
		if err := CheckOrganization(ctx, user.Organization.ID); err != nil {
			return OAuthCallbackResult{}, err
		}
		requirement, err := s.requiresMFAEnrollment(ctx, user.ID)
		if err != nil {
			return OAuthCallbackResult{}, err
		}
		user.MFAEnforced = requirement.Required
		if requirement.Required && !user.MFAEnabled {
			enrollmentToken, err := s.createMFAEnrollmentToken(ctx, user.ID, AdminPath(ctx, ""))
			if err != nil {
				return OAuthCallbackResult{}, err
			}
			return OAuthCallbackResult{
				User:         &user,
				RedirectPath: enrollmentRedirectPath(ctx, enrollmentToken, user.Organization.Slug),
			}, nil
		}
		if user.MFAEnabled {
			challengeToken, err := s.maybeCreateMFAChallenge(ctx, user.ID)
			if err != nil {
				return OAuthCallbackResult{}, err
			}
			return OAuthCallbackResult{
				User:         &user,
				RedirectPath: AdminPath(ctx, "login?challenge_token=") + url.QueryEscape(challengeToken) + "&org=" + url.QueryEscape(user.Organization.Slug),
			}, nil
		}
		sessionToken, err := s.createSessionForUser(ctx, user.ID, r)
		if err != nil {
			return OAuthCallbackResult{}, err
		}
		_, _ = s.db.ExecContext(ctx, `
UPDATE oauth_accounts
SET last_used_at = NOW()
WHERE user_id = $1 AND provider = $2;
`, user.ID, provider)
		return OAuthCallbackResult{
			User:         &user,
			SessionToken: sessionToken,
			RedirectPath: AdminPath(ctx, "?org=") + url.QueryEscape(user.Organization.Slug),
		}, nil
	default:
		return OAuthCallbackResult{}, errors.New("unsupported oauth flow")
	}
}

func (s *Service) resolveOAuthLoginUser(ctx context.Context, organizationID, provider string, identity oauthIdentity) (User, error) {
	var userID string
	err := s.db.QueryRowContext(ctx, `
SELECT user_id
FROM oauth_accounts
WHERE organization_id = $1 AND provider = $2 AND provider_user_id = $3;
`, organizationID, provider, identity.ProviderUserID).Scan(&userID)
	if err == nil {
		return s.loadUserByID(ctx, userID)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return User{}, fmt.Errorf("lookup oauth account by provider identity: %w", err)
	}

	if identity.EmailVerified && strings.TrimSpace(identity.Email) != "" {
		err = s.db.QueryRowContext(ctx, `
SELECT id
FROM users
WHERE organization_id = $1 AND email = $2 AND NOT invitation_pending;
`, organizationID, normalizeEmail(identity.Email)).Scan(&userID)
		if err == nil {
			if err := s.linkOAuthIdentity(ctx, userID, provider, identity); err != nil {
				return User{}, err
			}
			return s.loadUserByID(ctx, userID)
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return User{}, fmt.Errorf("lookup user by oauth email: %w", err)
		}
	}

	return User{}, errors.New("no existing account matches this oauth identity")
}

func (s *Service) linkOAuthIdentity(ctx context.Context, userID, provider string, identity oauthIdentity) error {
	user, err := s.loadUserByID(ctx, userID)
	if err != nil {
		return err
	}

	var existingUserID string
	err = s.db.QueryRowContext(ctx, `
SELECT user_id
FROM oauth_accounts
WHERE organization_id = $1 AND provider = $2 AND provider_user_id = $3;
`, user.Organization.ID, provider, identity.ProviderUserID).Scan(&existingUserID)
	if err == nil && existingUserID != userID {
		return errors.New("this oauth account is already linked to another user")
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("check oauth identity link: %w", err)
	}

	_, err = s.db.ExecContext(ctx, `
INSERT INTO oauth_accounts (organization_id, provider, provider_user_id, user_id, email, created_at, last_used_at)
VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
ON CONFLICT (organization_id, provider, provider_user_id) DO UPDATE
SET user_id = EXCLUDED.user_id,
    email = EXCLUDED.email,
    last_used_at = NOW();
`, user.Organization.ID, provider, identity.ProviderUserID, userID, normalizeEmail(identity.Email))
	if err != nil {
		return fmt.Errorf("upsert oauth link: %w", err)
	}
	return nil
}

func (s *Service) consumeOAuthState(ctx context.Context, provider, stateToken, origin string) (oauthStateRecord, error) {
	var record oauthStateRecord
	err := s.db.QueryRowContext(ctx, `
UPDATE oauth_states
SET consumed_at = NOW()
WHERE provider = $1
  AND token_hash = $2
  AND consumed_at IS NULL
  AND expires_at > NOW()
  AND callback_origin=$3
  AND ($4='' OR organization_id=$4)
RETURNING id, organization_id, provider, flow, COALESCE(user_id, ''), code_verifier, redirect_path;
`, provider, hashToken(stateToken), origin, boundOrganizationID(ctx)).Scan(&record.ID, &record.OrganizationID, &record.Provider, &record.Flow, &record.UserID, &record.CodeVerifier, &record.RedirectPath)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return oauthStateRecord{}, ErrUnauthorized
		}
		return oauthStateRecord{}, fmt.Errorf("consume oauth state: %w", err)
	}
	return record, nil
}

func (s *Service) loadOAuthProviderRuntime(ctx context.Context, organizationID, provider, baseURL string) (oauthProviderRuntime, error) {
	configs, err := s.ListOAuthProviders(ctx, organizationID, baseURL)
	if err != nil {
		return oauthProviderRuntime{}, err
	}

	var config OAuthProviderConfig
	found := false
	for _, item := range configs {
		if item.Provider == provider {
			config = item
			found = true
			break
		}
	}
	if !found {
		return oauthProviderRuntime{}, errors.New("unsupported oauth provider")
	}
	if !config.Enabled {
		return oauthProviderRuntime{}, errors.New("oauth provider is disabled")
	}

	secretCiphertext, err := s.loadOAuthProviderSecret(ctx, organizationID, provider)
	if err != nil {
		return oauthProviderRuntime{}, err
	}
	if strings.TrimSpace(secretCiphertext) == "" {
		return oauthProviderRuntime{}, errors.New("oauth provider secret is not configured")
	}
	clientSecret, err := s.decryptString(secretCiphertext)
	if err != nil {
		return oauthProviderRuntime{}, err
	}

	runtime := oauthProviderRuntime{
		Config:       config,
		ClientSecret: clientSecret,
	}

	switch provider {
	case "google":
		runtime.AuthorizeEndpoint = "https://accounts.google.com/o/oauth2/v2/auth"
		runtime.TokenEndpoint = "https://oauth2.googleapis.com/token"
		runtime.UserInfoEndpoint = "https://openidconnect.googleapis.com/v1/userinfo"
		runtime.Scopes = []string{"openid", "email", "profile"}
	case "github":
		runtime.AuthorizeEndpoint = "https://github.com/login/oauth/authorize"
		runtime.TokenEndpoint = "https://github.com/login/oauth/access_token"
		runtime.UserInfoEndpoint = "https://api.github.com/user"
		runtime.Scopes = []string{"read:user", "user:email"}
	case "oidc":
		document, err := fetchOIDCDiscovery(config)
		if err != nil {
			return oauthProviderRuntime{}, err
		}
		runtime.AuthorizeEndpoint = document.AuthorizationEndpoint
		runtime.TokenEndpoint = document.TokenEndpoint
		runtime.UserInfoEndpoint = document.UserinfoEndpoint
		runtime.Scopes = []string{"openid", "email", "profile"}
	default:
		return oauthProviderRuntime{}, errors.New("unsupported oauth provider")
	}

	return runtime, nil
}

func fetchOIDCDiscovery(config OAuthProviderConfig) (oauthDiscoveryDocument, error) {
	discoveryURL := strings.TrimSpace(config.DiscoveryURL)
	if discoveryURL == "" {
		issuer := strings.TrimRight(strings.TrimSpace(config.IssuerURL), "/")
		if issuer == "" {
			return oauthDiscoveryDocument{}, errors.New("oidc discovery metadata is not configured")
		}
		discoveryURL = issuer + "/.well-known/openid-configuration"
	}
	req, err := http.NewRequest(http.MethodGet, discoveryURL, nil)
	if err != nil {
		return oauthDiscoveryDocument{}, fmt.Errorf("build oidc discovery request: %w", err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return oauthDiscoveryDocument{}, fmt.Errorf("request oidc discovery metadata: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		return oauthDiscoveryDocument{}, fmt.Errorf("oidc discovery request failed with status %d", res.StatusCode)
	}
	var document oauthDiscoveryDocument
	if err := json.NewDecoder(res.Body).Decode(&document); err != nil {
		return oauthDiscoveryDocument{}, fmt.Errorf("decode oidc discovery metadata: %w", err)
	}
	if document.AuthorizationEndpoint == "" || document.TokenEndpoint == "" || document.UserinfoEndpoint == "" {
		return oauthDiscoveryDocument{}, errors.New("oidc discovery metadata is incomplete")
	}
	return document, nil
}

func exchangeOAuthCode(runtime oauthProviderRuntime, code, codeVerifier string) (string, error) {
	values := url.Values{}
	values.Set("grant_type", "authorization_code")
	values.Set("client_id", runtime.Config.ClientID)
	values.Set("client_secret", runtime.ClientSecret)
	values.Set("redirect_uri", runtime.Config.CallbackURL)
	values.Set("code", strings.TrimSpace(code))
	if runtime.Config.Provider != "github" {
		values.Set("code_verifier", codeVerifier)
	}
	req, err := http.NewRequest(http.MethodPost, runtime.TokenEndpoint, strings.NewReader(values.Encode()))
	if err != nil {
		return "", fmt.Errorf("build oauth token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("exchange oauth code: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		body, _ := io.ReadAll(io.LimitReader(res.Body, 2048))
		return "", fmt.Errorf("oauth token exchange failed with status %d: %s", res.StatusCode, strings.TrimSpace(string(body)))
	}
	var payload struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		return "", fmt.Errorf("decode oauth token response: %w", err)
	}
	if strings.TrimSpace(payload.AccessToken) == "" {
		return "", errors.New("oauth token response did not include an access token")
	}
	return payload.AccessToken, nil
}

func fetchOAuthIdentity(runtime oauthProviderRuntime, accessToken string) (oauthIdentity, error) {
	switch runtime.Config.Provider {
	case "github":
		return fetchGitHubIdentity(accessToken)
	default:
		return fetchOIDCIdentity(runtime.UserInfoEndpoint, accessToken)
	}
}

func fetchOIDCIdentity(userInfoEndpoint, accessToken string) (oauthIdentity, error) {
	req, err := http.NewRequest(http.MethodGet, userInfoEndpoint, nil)
	if err != nil {
		return oauthIdentity{}, fmt.Errorf("build oauth userinfo request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return oauthIdentity{}, fmt.Errorf("request oauth userinfo: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		return oauthIdentity{}, fmt.Errorf("oauth userinfo request failed with status %d", res.StatusCode)
	}
	var payload struct {
		Subject       string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
	}
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		return oauthIdentity{}, fmt.Errorf("decode oauth userinfo response: %w", err)
	}
	if payload.Subject == "" {
		return oauthIdentity{}, errors.New("oauth userinfo payload did not include a subject")
	}
	return oauthIdentity{
		ProviderUserID: payload.Subject,
		Email:          normalizeEmail(payload.Email),
		EmailVerified:  payload.EmailVerified,
		Name:           strings.TrimSpace(payload.Name),
	}, nil
}

func fetchGitHubIdentity(accessToken string) (oauthIdentity, error) {
	req, err := http.NewRequest(http.MethodGet, "https://api.github.com/user", nil)
	if err != nil {
		return oauthIdentity{}, fmt.Errorf("build github user request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github+json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return oauthIdentity{}, fmt.Errorf("request github user: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		return oauthIdentity{}, fmt.Errorf("github user request failed with status %d", res.StatusCode)
	}
	var user struct {
		ID    int64  `json:"id"`
		Name  string `json:"name"`
		Login string `json:"login"`
		Email string `json:"email"`
	}
	if err := json.NewDecoder(res.Body).Decode(&user); err != nil {
		return oauthIdentity{}, fmt.Errorf("decode github user response: %w", err)
	}
	email := normalizeEmail(user.Email)
	verified := email != ""
	if email == "" {
		email, verified, err = fetchGitHubPrimaryEmail(accessToken)
		if err != nil {
			return oauthIdentity{}, err
		}
	}
	name := strings.TrimSpace(user.Name)
	if name == "" {
		name = strings.TrimSpace(user.Login)
	}
	return oauthIdentity{
		ProviderUserID: fmt.Sprintf("%d", user.ID),
		Email:          email,
		EmailVerified:  verified,
		Name:           name,
	}, nil
}

func fetchGitHubPrimaryEmail(accessToken string) (string, bool, error) {
	req, err := http.NewRequest(http.MethodGet, "https://api.github.com/user/emails", nil)
	if err != nil {
		return "", false, fmt.Errorf("build github emails request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github+json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", false, fmt.Errorf("request github emails: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		return "", false, fmt.Errorf("github emails request failed with status %d", res.StatusCode)
	}
	var emails []struct {
		Email    string `json:"email"`
		Primary  bool   `json:"primary"`
		Verified bool   `json:"verified"`
	}
	if err := json.NewDecoder(res.Body).Decode(&emails); err != nil {
		return "", false, fmt.Errorf("decode github emails response: %w", err)
	}
	for _, item := range emails {
		if item.Primary && item.Verified {
			return normalizeEmail(item.Email), true, nil
		}
	}
	for _, item := range emails {
		if item.Verified {
			return normalizeEmail(item.Email), true, nil
		}
	}
	return "", false, nil
}

func (s *Service) createSessionForUser(ctx context.Context, userID string, r *http.Request) (string, error) {
	user, err := s.loadUserByID(ctx, userID)
	if err != nil {
		return "", err
	}
	sessionID, err := randomID("ses")
	if err != nil {
		return "", err
	}
	sessionToken, err := randomToken()
	if err != nil {
		return "", err
	}
	now := time.Now().UTC()
	sessionTTL, err := s.sessionTTL(ctx, user.Organization.ID)
	if err != nil {
		return "", err
	}
	expiresAt := now.Add(sessionTTL)
	ipAddress := ""
	userAgent := ""
	if r != nil {
		ipAddress = clientIP(r)
		userAgent = truncate(r.UserAgent(), 512)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("begin oauth session transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
UPDATE users
SET last_login_at = $2, updated_at = $2
WHERE id = $1;
`, userID, now)
	if err != nil {
		return "", fmt.Errorf("touch user after oauth login: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
INSERT INTO sessions (id, organization_id, user_id, token_hash, ip, user_agent, expires_at, created_at, last_used_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8);
`, sessionID, user.Organization.ID, userID, hashToken(sessionToken), ipAddress, userAgent, expiresAt, now)
	if err != nil {
		return "", fmt.Errorf("insert oauth session: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit oauth session transaction: %w", err)
	}
	return sessionToken, nil
}

func (s *Service) loadUserByID(ctx context.Context, userID string) (User, error) {
	var user User
	err := s.db.QueryRowContext(ctx, `
SELECT u.id, u.email, u.name, u.is_owner, o.id, o.name, o.slug, o.description, o.created_at, o.updated_at, u.email_verified, u.mfa_enabled, u.created_at, u.last_login_at
FROM users u
JOIN organizations o ON o.id = u.organization_id
WHERE u.id = $1 AND NOT u.invitation_pending;
`, userID).Scan(
		&user.ID,
		&user.Email,
		&user.Name,
		&user.IsOwner,
		&user.Organization.ID,
		&user.Organization.Name,
		&user.Organization.Slug,
		&user.Organization.Description,
		&user.Organization.CreatedAt,
		&user.Organization.UpdatedAt,
		&user.EmailVerified,
		&user.MFAEnabled,
		&user.CreatedAt,
		&user.LastLoginAt,
	)
	if err != nil {
		return User{}, fmt.Errorf("load user by id: %w", err)
	}
	if err := CheckOrganization(ctx, user.Organization.ID); err != nil {
		return User{}, err
	}
	requirement, err := s.requiresMFAEnrollment(ctx, user.ID)
	if err != nil {
		return User{}, err
	}
	user.MFAEnforced = requirement.Required
	return user, nil
}
