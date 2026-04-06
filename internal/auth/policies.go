package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
)

type SecurityPolicy struct {
	SessionTTLHours   int       `json:"session_ttl_hours"`
	PasswordMinLength int       `json:"password_min_length"`
	RequireUppercase  bool      `json:"require_uppercase"`
	RequireNumbers    bool      `json:"require_numbers"`
	RequireSpecial    bool      `json:"require_special"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type UpdateSecurityPolicyInput struct {
	SessionTTLHours   int  `json:"session_ttl_hours"`
	PasswordMinLength int  `json:"password_min_length"`
	RequireUppercase  bool `json:"require_uppercase"`
	RequireNumbers    bool `json:"require_numbers"`
	RequireSpecial    bool `json:"require_special"`
}

func (s *Service) GetSecurityPolicyForOrganization(ctx context.Context, organizationID string) (SecurityPolicy, error) {
	if strings.TrimSpace(organizationID) == "" {
		return s.defaultSecurityPolicy(), nil
	}
	row := s.db.QueryRowContext(ctx, `
SELECT session_ttl_hours, password_min_length, require_uppercase, require_numbers, require_special, updated_at
FROM auth_settings
WHERE organization_id = $1;
`, organizationID)

	var policy SecurityPolicy
	if err := row.Scan(
		&policy.SessionTTLHours,
		&policy.PasswordMinLength,
		&policy.RequireUppercase,
		&policy.RequireNumbers,
		&policy.RequireSpecial,
		&policy.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return s.defaultSecurityPolicy(), nil
		}
		return SecurityPolicy{}, fmt.Errorf("load security policy: %w", err)
	}
	return policy, nil
}

func (s *Service) UpdateSecurityPolicy(ctx context.Context, input UpdateSecurityPolicyInput) (SecurityPolicy, error) {
	return SecurityPolicy{}, errors.New("organization is required")
}

func (s *Service) UpdateSecurityPolicyForOrganization(ctx context.Context, organizationID string, input UpdateSecurityPolicyInput) (SecurityPolicy, error) {
	if strings.TrimSpace(organizationID) == "" {
		return SecurityPolicy{}, errors.New("organization is required")
	}
	if input.SessionTTLHours < 1 {
		return SecurityPolicy{}, errors.New("session ttl must be at least 1 hour")
	}
	if input.PasswordMinLength < 8 {
		return SecurityPolicy{}, errors.New("password minimum length must be at least 8")
	}
	if input.PasswordMinLength > 128 {
		return SecurityPolicy{}, errors.New("password minimum length must be 128 or less")
	}

	_, err := s.db.ExecContext(ctx, `
UPDATE auth_settings
SET session_ttl_hours = $1,
    password_min_length = $2,
    require_uppercase = $3,
    require_numbers = $4,
    require_special = $5,
    updated_at = NOW()
WHERE organization_id = $6;
`, input.SessionTTLHours, input.PasswordMinLength, input.RequireUppercase, input.RequireNumbers, input.RequireSpecial, organizationID)
	if err != nil {
		return SecurityPolicy{}, fmt.Errorf("update security policy: %w", err)
	}
	return s.GetSecurityPolicyForOrganization(ctx, organizationID)
}

func (s *Service) effectiveSecurityPolicy(ctx context.Context, organizationID string) (SecurityPolicy, error) {
	policy, err := s.GetSecurityPolicyForOrganization(ctx, organizationID)
	if err != nil {
		return SecurityPolicy{}, err
	}
	if policy.SessionTTLHours < 1 {
		policy.SessionTTLHours = int(s.config.SessionTTL / time.Hour)
	}
	if policy.PasswordMinLength < 1 {
		policy.PasswordMinLength = s.config.PasswordMinLength
	}
	return policy, nil
}

func (s *Service) defaultSecurityPolicy() SecurityPolicy {
	return SecurityPolicy{
		SessionTTLHours:   int(s.config.SessionTTL / time.Hour),
		PasswordMinLength: s.config.PasswordMinLength,
		UpdatedAt:         time.Now().UTC(),
	}
}

func (s *Service) sessionTTL(ctx context.Context, organizationID string) (time.Duration, error) {
	policy, err := s.effectiveSecurityPolicy(ctx, organizationID)
	if err != nil {
		return 0, err
	}
	return time.Duration(policy.SessionTTLHours) * time.Hour, nil
}

func (s *Service) validatePasswordWithPolicy(ctx context.Context, organizationID, password string) error {
	policy, err := s.effectiveSecurityPolicy(ctx, organizationID)
	if err != nil {
		return err
	}
	value := strings.TrimSpace(password)
	if len(value) < policy.PasswordMinLength {
		return fmt.Errorf("password must be at least %d characters", policy.PasswordMinLength)
	}

	var hasUpper bool
	var hasNumber bool
	var hasSpecial bool
	for _, r := range value {
		switch {
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsDigit(r):
			hasNumber = true
		case unicode.IsPunct(r) || unicode.IsSymbol(r):
			hasSpecial = true
		}
	}

	if policy.RequireUppercase && !hasUpper {
		return errors.New("password must include an uppercase letter")
	}
	if policy.RequireNumbers && !hasNumber {
		return errors.New("password must include a number")
	}
	if policy.RequireSpecial && !hasSpecial {
		return errors.New("password must include a special character")
	}
	return nil
}
