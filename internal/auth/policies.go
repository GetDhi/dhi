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
	if input.SessionTTLHours < 1 || input.SessionTTLHours > 87600 {
		return SecurityPolicy{}, errors.New("session lifetime must be between 1 and 87600 hours")
	}
	if input.PasswordMinLength < 8 {
		return SecurityPolicy{}, errors.New("password minimum length must be at least 8")
	}
	if input.PasswordMinLength > 128 {
		return SecurityPolicy{}, errors.New("password minimum length must be 128 or less")
	}

	_, err := s.db.ExecContext(ctx, `
INSERT INTO auth_settings (id, organization_id, session_ttl_hours, password_min_length, require_uppercase, require_numbers, require_special, updated_at)
VALUES ($6, $6, $1, $2, $3, $4, $5, NOW())
ON CONFLICT (organization_id) DO UPDATE
SET session_ttl_hours = EXCLUDED.session_ttl_hours,
    password_min_length = EXCLUDED.password_min_length,
    require_uppercase = EXCLUDED.require_uppercase,
    require_numbers = EXCLUDED.require_numbers,
    require_special = EXCLUDED.require_special,
    updated_at = NOW();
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
	return validatePasswordPolicy(policy, password)
}

func validatePasswordPolicy(policy SecurityPolicy, password string) error {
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
