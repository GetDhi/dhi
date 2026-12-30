package auth

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"database/sql"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	qrcode "github.com/skip2/go-qrcode"
)

var ErrMFARequired = errors.New("multi-factor authentication required")

type MFAChallengeRequiredError struct {
	ChallengeToken string
}

func (e *MFAChallengeRequiredError) Error() string {
	return ErrMFARequired.Error()
}

func (e *MFAChallengeRequiredError) Unwrap() error {
	return ErrMFARequired
}

type MFAStatus struct {
	Enabled              bool `json:"enabled"`
	BackupCodesRemaining int  `json:"backup_codes_remaining"`
}

type MFASetup struct {
	SetupToken    string    `json:"setup_token"`
	Secret        string    `json:"secret"`
	SecretDisplay string    `json:"secret_display"`
	OTPAuthURL    string    `json:"otpauth_url"`
	BackupCodes   []string  `json:"backup_codes"`
	ExpiresAt     time.Time `json:"expires_at"`
}

type MFAEnableInput struct {
	SetupToken      string `json:"setup_token"`
	Code            string `json:"code"`
	EnrollmentToken string `json:"enrollment_token"`
}

type MFADisableInput struct {
	Password string `json:"password"`
	Code     string `json:"code"`
}

type MFALoginVerifyInput struct {
	ChallengeToken string `json:"challenge_token"`
	Code           string `json:"code"`
}

func (s *Service) GetMFAStatus(ctx context.Context, token string) (MFAStatus, error) {
	user, err := s.CurrentUser(ctx, token)
	if err != nil {
		return MFAStatus{}, err
	}

	hashes, err := s.loadBackupCodeHashes(ctx, user.ID)
	if err != nil {
		return MFAStatus{}, err
	}

	return MFAStatus{
		Enabled:              user.MFAEnabled,
		BackupCodesRemaining: len(hashes),
	}, nil
}

func (s *Service) BeginMFASetup(ctx context.Context, token, enrollmentToken string) (MFASetup, error) {
	user, _, err := s.resolveMFASetupUser(ctx, token, enrollmentToken)
	if err != nil {
		return MFASetup{}, err
	}
	if user.MFAEnabled {
		return MFASetup{}, errors.New("two-factor authentication is already enabled")
	}

	secret, err := generateTOTPSecret()
	if err != nil {
		return MFASetup{}, err
	}
	backupCodes, backupHashes, err := generateBackupCodes()
	if err != nil {
		return MFASetup{}, err
	}
	setupToken, err := randomToken()
	if err != nil {
		return MFASetup{}, err
	}
	setupID, err := randomID("mfs")
	if err != nil {
		return MFASetup{}, err
	}
	secretCiphertext, err := s.encryptString(secret)
	if err != nil {
		return MFASetup{}, err
	}
	backupJSON, err := marshalStringSlice(backupHashes)
	if err != nil {
		return MFASetup{}, err
	}
	expiresAt := time.Now().UTC().Add(10 * time.Minute)

	_, err = s.db.ExecContext(ctx, `
UPDATE mfa_setup_tokens
SET consumed_at = NOW()
WHERE user_id = $1 AND consumed_at IS NULL;
`, user.ID)
	if err != nil {
		return MFASetup{}, fmt.Errorf("expire prior mfa setup tokens: %w", err)
	}

	_, err = s.db.ExecContext(ctx, `
INSERT INTO mfa_setup_tokens (id, user_id, token_hash, secret_ciphertext, backup_code_hashes, expires_at)
VALUES ($1, $2, $3, $4, $5::jsonb, $6);
`, setupID, user.ID, hashToken(setupToken), secretCiphertext, backupJSON, expiresAt)
	if err != nil {
		return MFASetup{}, fmt.Errorf("insert mfa setup token: %w", err)
	}

	return MFASetup{
		SetupToken:    setupToken,
		Secret:        secret,
		SecretDisplay: formatSecret(secret),
		OTPAuthURL:    buildOTPAuthURL(user.Organization.Name+" ("+user.Email+")", secret),
		BackupCodes:   backupCodes,
		ExpiresAt:     expiresAt,
	}, nil
}

func (s *Service) EnableMFA(ctx context.Context, token string, input MFAEnableInput) (User, string, string, error) {
	user, enrollment, err := s.resolveMFASetupUser(ctx, token, input.EnrollmentToken)
	if err != nil {
		return User{}, "", "", err
	}

	setupToken := strings.TrimSpace(input.SetupToken)
	if setupToken == "" {
		return User{}, "", "", errors.New("setup token is required")
	}

	var setupID string
	var secretCiphertext string
	var backupJSON string
	err = s.db.QueryRowContext(ctx, `
SELECT id, secret_ciphertext, backup_code_hashes::text
FROM mfa_setup_tokens
WHERE user_id = $1
  AND token_hash = $2
  AND consumed_at IS NULL
  AND expires_at > NOW();
`, user.ID, hashToken(setupToken)).Scan(&setupID, &secretCiphertext, &backupJSON)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, "", "", ErrUnauthorized
		}
		return User{}, "", "", fmt.Errorf("load mfa setup token: %w", err)
	}

	secret, err := s.decryptString(secretCiphertext)
	if err != nil {
		return User{}, "", "", err
	}
	if !verifyTOTP(secret, input.Code, time.Now().UTC()) {
		return User{}, "", "", errors.New("invalid verification code")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return User{}, "", "", fmt.Errorf("begin mfa enable transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
UPDATE users
SET mfa_enabled = TRUE,
    mfa_secret_ciphertext = $2,
    mfa_backup_code_hashes = $3::jsonb,
    updated_at = NOW()
WHERE id = $1;
`, user.ID, secretCiphertext, backupJSON)
	if err != nil {
		return User{}, "", "", fmt.Errorf("enable mfa on user: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
UPDATE mfa_setup_tokens
SET consumed_at = NOW()
WHERE id = $1;
`, setupID)
	if err != nil {
		return User{}, "", "", fmt.Errorf("consume mfa setup token: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return User{}, "", "", fmt.Errorf("commit mfa enable transaction: %w", err)
	}

	user.MFAEnabled = true
	if enrollment {
		redirectPath, err := s.consumeEnrollmentToken(ctx, input.EnrollmentToken)
		if err != nil {
			return User{}, "", "", err
		}
		sessionToken, err := s.createSessionForUser(ctx, user.ID, nil)
		if err != nil {
			return User{}, "", "", err
		}
		return user, sessionToken, redirectPath, nil
	}

	return user, "", "", nil
}

func (s *Service) MFASetupQRCode(ctx context.Context, token, enrollmentToken, setupToken string) ([]byte, error) {
	user, _, err := s.resolveMFASetupUser(ctx, token, enrollmentToken)
	if err != nil {
		return nil, err
	}

	setupToken = strings.TrimSpace(setupToken)
	if setupToken == "" {
		return nil, errors.New("setup token is required")
	}

	var secretCiphertext string
	err = s.db.QueryRowContext(ctx, `
SELECT secret_ciphertext
FROM mfa_setup_tokens
WHERE user_id = $1
  AND token_hash = $2
  AND consumed_at IS NULL
  AND expires_at > NOW();
`, user.ID, hashToken(setupToken)).Scan(&secretCiphertext)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUnauthorized
		}
		return nil, fmt.Errorf("load mfa setup token: %w", err)
	}

	secret, err := s.decryptString(secretCiphertext)
	if err != nil {
		return nil, err
	}

	png, err := qrcode.Encode(buildOTPAuthURL(user.Organization.Name+" ("+user.Email+")", secret), qrcode.Medium, 256)
	if err != nil {
		return nil, fmt.Errorf("encode mfa setup qr code: %w", err)
	}

	return png, nil
}

func (s *Service) resolveMFASetupUser(ctx context.Context, token, enrollmentToken string) (User, bool, error) {
	if strings.TrimSpace(enrollmentToken) != "" {
		record, err := s.loadEnrollmentUser(ctx, enrollmentToken)
		if err != nil {
			return User{}, false, err
		}
		return record.User, true, nil
	}

	user, err := s.CurrentUser(ctx, token)
	if err != nil {
		return User{}, false, err
	}
	return user, false, nil
}

func (s *Service) DisableMFA(ctx context.Context, token string, input MFADisableInput) (User, error) {
	user, err := s.CurrentUser(ctx, token)
	if err != nil {
		return User{}, err
	}
	if !user.MFAEnabled {
		return User{}, errors.New("two-factor authentication is not enabled")
	}
	if user.MFAEnforced {
		return User{}, errors.New("two-factor authentication is required by your organization")
	}

	passwordHash, passwordAlgo, secretCiphertext, backupHashes, err := s.loadMFAUserCredentials(ctx, user.ID)
	if err != nil {
		return User{}, err
	}
	if strings.TrimSpace(input.Password) == "" {
		return User{}, errors.New("password is required")
	}
	if passwordAlgo != passwordAlgorithm {
		return User{}, fmt.Errorf("unsupported password algorithm: %s", passwordAlgo)
	}
	match, _, err := s.hasher.Verify(input.Password, passwordHash)
	if err != nil {
		return User{}, fmt.Errorf("verify password for mfa disable: %w", err)
	}
	if !match {
		return User{}, ErrInvalidCredentials
	}

	secret, err := s.decryptString(secretCiphertext)
	if err != nil {
		return User{}, err
	}
	remaining, err := validateMFAWithBackup(secret, backupHashes, input.Code, time.Now().UTC())
	if err != nil {
		return User{}, err
	}
	remainingJSON, err := marshalStringSlice(remaining)
	if err != nil {
		return User{}, err
	}

	_, err = s.db.ExecContext(ctx, `
UPDATE users
SET mfa_enabled = FALSE,
    mfa_secret_ciphertext = NULL,
    mfa_backup_code_hashes = $2::jsonb,
    updated_at = NOW()
WHERE id = $1;
`, user.ID, remainingJSON)
	if err != nil {
		return User{}, fmt.Errorf("disable mfa on user: %w", err)
	}

	user.MFAEnabled = false
	return user, nil
}

func (s *Service) VerifyMFALogin(ctx context.Context, input MFALoginVerifyInput, r *http.Request) (User, string, error) {
	challengeToken := strings.TrimSpace(input.ChallengeToken)
	if challengeToken == "" {
		return User{}, "", errors.New("challenge token is required")
	}

	var challengeID string
	var userID string
	err := s.db.QueryRowContext(ctx, `
SELECT id, user_id
FROM mfa_login_challenges
WHERE token_hash = $1
  AND consumed_at IS NULL
  AND expires_at > NOW();
`, hashToken(challengeToken)).Scan(&challengeID, &userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, "", ErrUnauthorized
		}
		return User{}, "", fmt.Errorf("lookup mfa login challenge: %w", err)
	}

	user, secretCiphertext, backupHashes, err := s.loadMFAUser(ctx, userID)
	if err != nil {
		return User{}, "", err
	}
	if !user.MFAEnabled {
		return User{}, "", errors.New("two-factor authentication is not enabled for this account")
	}
	secret, err := s.decryptString(secretCiphertext)
	if err != nil {
		return User{}, "", err
	}
	remainingHashes, err := validateMFAWithBackup(secret, backupHashes, input.Code, time.Now().UTC())
	if err != nil {
		return User{}, "", err
	}

	sessionID, err := randomID("ses")
	if err != nil {
		return User{}, "", err
	}
	sessionToken, err := randomToken()
	if err != nil {
		return User{}, "", err
	}
	now := time.Now().UTC()
	sessionTTL, err := s.sessionTTL(ctx, user.Organization.ID)
	if err != nil {
		return User{}, "", err
	}
	expiresAt := now.Add(sessionTTL)
	remainingJSON, err := marshalStringSlice(remainingHashes)
	if err != nil {
		return User{}, "", err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return User{}, "", fmt.Errorf("begin mfa login verify transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
UPDATE mfa_login_challenges
SET consumed_at = NOW()
WHERE id = $1;
`, challengeID)
	if err != nil {
		return User{}, "", fmt.Errorf("consume mfa login challenge: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
UPDATE users
SET last_login_at = $2,
    mfa_backup_code_hashes = $3::jsonb,
    updated_at = $2
WHERE id = $1;
`, user.ID, now, remainingJSON)
	if err != nil {
		return User{}, "", fmt.Errorf("update user after mfa verify: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
INSERT INTO sessions (id, organization_id, user_id, token_hash, ip, user_agent, expires_at, created_at, last_used_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8);
`, sessionID, user.Organization.ID, user.ID, hashToken(sessionToken), clientIP(r), truncate(r.UserAgent(), 512), expiresAt, now)
	if err != nil {
		return User{}, "", fmt.Errorf("insert session after mfa verify: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return User{}, "", fmt.Errorf("commit mfa login verify transaction: %w", err)
	}

	user.LastLoginAt = &now
	return user, sessionToken, nil
}

func (s *Service) maybeCreateMFAChallenge(ctx context.Context, userID string) (string, error) {
	secretCiphertext, err := s.loadMFASecretCiphertext(ctx, userID)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(secretCiphertext) == "" {
		return "", errors.New("multi-factor authentication is enabled but not configured correctly")
	}

	challengeToken, err := randomToken()
	if err != nil {
		return "", err
	}
	challengeID, err := randomID("mfc")
	if err != nil {
		return "", err
	}

	_, err = s.db.ExecContext(ctx, `
UPDATE mfa_login_challenges
SET consumed_at = NOW()
WHERE user_id = $1 AND consumed_at IS NULL;
`, userID)
	if err != nil {
		return "", fmt.Errorf("expire prior mfa login challenges: %w", err)
	}

	_, err = s.db.ExecContext(ctx, `
INSERT INTO mfa_login_challenges (id, user_id, token_hash, expires_at)
VALUES ($1, $2, $3, $4);
`, challengeID, userID, hashToken(challengeToken), time.Now().UTC().Add(10*time.Minute))
	if err != nil {
		return "", fmt.Errorf("insert mfa login challenge: %w", err)
	}

	return challengeToken, nil
}

func (s *Service) loadMFASecretCiphertext(ctx context.Context, userID string) (string, error) {
	var secretCiphertext string
	err := s.db.QueryRowContext(ctx, `
SELECT COALESCE(mfa_secret_ciphertext, '')
FROM users
WHERE id = $1;
`, userID).Scan(&secretCiphertext)
	if err != nil {
		return "", fmt.Errorf("load mfa secret ciphertext: %w", err)
	}
	return secretCiphertext, nil
}

func (s *Service) loadBackupCodeHashes(ctx context.Context, userID string) ([]string, error) {
	var backupJSON string
	err := s.db.QueryRowContext(ctx, `
SELECT COALESCE(mfa_backup_code_hashes::text, '[]')
FROM users
WHERE id = $1;
`, userID).Scan(&backupJSON)
	if err != nil {
		return nil, fmt.Errorf("load backup code hashes: %w", err)
	}
	return unmarshalStringSlice(backupJSON)
}

func (s *Service) loadMFAUser(ctx context.Context, userID string) (User, string, []string, error) {
	var user User
	var secretCiphertext string
	var backupJSON string
	err := s.db.QueryRowContext(ctx, `
SELECT u.id, u.email, u.name, u.is_owner, o.id, o.name, o.slug, o.description, o.created_at, o.updated_at, u.email_verified, u.mfa_enabled, u.created_at, u.last_login_at,
       COALESCE(mfa_secret_ciphertext, ''), COALESCE(mfa_backup_code_hashes::text, '[]')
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
		&secretCiphertext,
		&backupJSON,
	)
	if err != nil {
		return User{}, "", nil, fmt.Errorf("load mfa user: %w", err)
	}
	if err := CheckOrganization(ctx, user.Organization.ID); err != nil {
		return User{}, "", nil, err
	}
	hashes, err := unmarshalStringSlice(backupJSON)
	if err != nil {
		return User{}, "", nil, err
	}
	return user, secretCiphertext, hashes, nil
}

func (s *Service) loadMFAUserCredentials(ctx context.Context, userID string) (string, string, string, []string, error) {
	var passwordHash string
	var passwordAlgo string
	var secretCiphertext string
	var backupJSON string
	err := s.db.QueryRowContext(ctx, `
SELECT password_hash, password_algo, COALESCE(mfa_secret_ciphertext, ''), COALESCE(mfa_backup_code_hashes::text, '[]')
FROM users
WHERE id = $1;
`, userID).Scan(&passwordHash, &passwordAlgo, &secretCiphertext, &backupJSON)
	if err != nil {
		return "", "", "", nil, fmt.Errorf("load mfa user credentials: %w", err)
	}
	hashes, err := unmarshalStringSlice(backupJSON)
	if err != nil {
		return "", "", "", nil, err
	}
	return passwordHash, passwordAlgo, secretCiphertext, hashes, nil
}

func (s *Service) encryptString(value string) (string, error) {
	if strings.TrimSpace(s.appKey) == "" {
		return "", errors.New("app secret key is required for encryption")
	}
	block, err := aes.NewCipher(deriveKey(s.appKey))
	if err != nil {
		return "", fmt.Errorf("create cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("create gcm: %w", err)
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("generate nonce: %w", err)
	}
	ciphertext := gcm.Seal(nil, nonce, []byte(value), nil)
	payload := append(nonce, ciphertext...)
	return base64.RawStdEncoding.EncodeToString(payload), nil
}

func (s *Service) decryptString(ciphertext string) (string, error) {
	if strings.TrimSpace(ciphertext) == "" {
		return "", errors.New("ciphertext is required")
	}
	block, err := aes.NewCipher(deriveKey(s.appKey))
	if err != nil {
		return "", fmt.Errorf("create cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("create gcm: %w", err)
	}
	payload, err := base64.RawStdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", fmt.Errorf("decode ciphertext: %w", err)
	}
	if len(payload) < gcm.NonceSize() {
		return "", errors.New("ciphertext payload is invalid")
	}
	nonce := payload[:gcm.NonceSize()]
	encrypted := payload[gcm.NonceSize():]
	plaintext, err := gcm.Open(nil, nonce, encrypted, nil)
	if err != nil {
		return "", fmt.Errorf("decrypt ciphertext: %w", err)
	}
	return string(plaintext), nil
}

func deriveKey(secret string) []byte {
	sum := sha256.Sum256([]byte(secret))
	return sum[:]
}

func generateTOTPSecret() (string, error) {
	buf := make([]byte, 20)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate totp secret: %w", err)
	}
	return strings.TrimRight(base32.StdEncoding.EncodeToString(buf), "="), nil
}

func generateBackupCodes() ([]string, []string, error) {
	codes := make([]string, 0, 8)
	hashes := make([]string, 0, 8)
	for i := 0; i < 8; i++ {
		buf := make([]byte, 6)
		if _, err := rand.Read(buf); err != nil {
			return nil, nil, fmt.Errorf("generate backup code: %w", err)
		}
		raw := strings.ToUpper(hex.EncodeToString(buf))
		code := raw[0:4] + "-" + raw[4:8] + "-" + raw[8:12]
		codes = append(codes, code)
		hashes = append(hashes, hashBackupCode(code))
	}
	return codes, hashes, nil
}

func hashBackupCode(code string) string {
	normalized := normalizeMFACode(code)
	sum := sha256.Sum256([]byte(normalized))
	return hex.EncodeToString(sum[:])
}

func formatSecret(secret string) string {
	parts := make([]string, 0, (len(secret)+3)/4)
	for i := 0; i < len(secret); i += 4 {
		end := i + 4
		if end > len(secret) {
			end = len(secret)
		}
		parts = append(parts, secret[i:end])
	}
	return strings.Join(parts, " ")
}

func buildOTPAuthURL(email, secret string) string {
	label := url.PathEscape("Dhi:" + strings.TrimSpace(email))
	values := url.Values{}
	values.Set("secret", secret)
	values.Set("issuer", "Dhi")
	values.Set("algorithm", "SHA1")
	values.Set("digits", "6")
	values.Set("period", "30")
	return "otpauth://totp/" + label + "?" + values.Encode()
}

func verifyTOTP(secret, code string, now time.Time) bool {
	normalized := normalizeMFACode(code)
	if len(normalized) != 6 {
		return false
	}
	for _, offset := range []int64{-1, 0, 1} {
		if generateTOTP(secret, now.Add(time.Duration(offset*30)*time.Second)) == normalized {
			return true
		}
	}
	return false
}

func generateTOTP(secret string, t time.Time) string {
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.ToUpper(strings.TrimSpace(secret)))
	if err != nil {
		return ""
	}
	counter := uint64(t.Unix() / 30)
	msg := make([]byte, 8)
	binary.BigEndian.PutUint64(msg, counter)
	mac := hmac.New(sha1.New, key)
	_, _ = mac.Write(msg)
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	code := (int(sum[offset])&0x7f)<<24 |
		int(sum[offset+1])<<16 |
		int(sum[offset+2])<<8 |
		int(sum[offset+3])
	return fmt.Sprintf("%06d", code%1000000)
}

func validateMFAWithBackup(secret string, backupHashes []string, code string, now time.Time) ([]string, error) {
	if verifyTOTP(secret, code, now) {
		return backupHashes, nil
	}

	hashed := hashBackupCode(code)
	for index, candidate := range backupHashes {
		if candidate != hashed {
			continue
		}
		remaining := append([]string{}, backupHashes[:index]...)
		remaining = append(remaining, backupHashes[index+1:]...)
		return remaining, nil
	}

	return nil, errors.New("invalid verification code")
}

func normalizeMFACode(value string) string {
	cleaned := strings.ToUpper(strings.TrimSpace(value))
	cleaned = strings.ReplaceAll(cleaned, " ", "")
	cleaned = strings.ReplaceAll(cleaned, "-", "")
	return cleaned
}

func marshalStringSlice(values []string) (string, error) {
	if values == nil {
		values = []string{}
	}
	data, err := json.Marshal(values)
	if err != nil {
		return "", fmt.Errorf("marshal string slice: %w", err)
	}
	return string(data), nil
}

func unmarshalStringSlice(value string) ([]string, error) {
	if strings.TrimSpace(value) == "" {
		return []string{}, nil
	}
	var out []string
	if err := json.Unmarshal([]byte(value), &out); err != nil {
		return nil, fmt.Errorf("unmarshal string slice: %w", err)
	}
	return out, nil
}
