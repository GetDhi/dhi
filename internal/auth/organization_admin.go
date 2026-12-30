package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

type UpdateOrganizationInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type CreateOrganizationInput struct {
	Password    string `json:"password"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
}

func (s *Service) UpdateOrganization(ctx context.Context, token string, input UpdateOrganizationInput) (OrganizationSummary, error) {
	user, err := s.CurrentUser(ctx, token)
	if err != nil {
		return OrganizationSummary{}, err
	}
	if !user.IsOwner {
		return OrganizationSummary{}, ErrUnauthorized
	}

	name := strings.TrimSpace(input.Name)
	if name == "" {
		return OrganizationSummary{}, errors.New("organization name is required")
	}
	description := strings.TrimSpace(input.Description)

	_, err = s.db.ExecContext(ctx, `
UPDATE organizations
SET name = $2,
    description = $3,
    updated_at = NOW()
WHERE id = $1;
`, user.Organization.ID, name, description)
	if err != nil {
		return OrganizationSummary{}, fmt.Errorf("update organization: %w", err)
	}

	return s.organizationBySlug(ctx, user.Organization.Slug)
}

func (s *Service) CreateOrganizationFromCurrentUser(ctx context.Context, token string, input CreateOrganizationInput, r *http.Request) (User, string, error) {
	if !AddressFromContext(ctx).Shared {
		return User{}, "", errors.New("use the shared CMS address to create organizations")
	}
	currentUser, err := s.CurrentUser(ctx, token)
	if err != nil {
		return User{}, "", err
	}
	if !currentUser.IsOwner {
		return User{}, "", ErrUnauthorized
	}

	name := strings.TrimSpace(input.Name)
	if name == "" {
		return User{}, "", errors.New("organization name is required")
	}
	slug := normalizeOrganizationSlug(input.Slug)
	if slug == "" {
		slug = normalizeOrganizationSlug(name)
	}
	if slug == "" {
		return User{}, "", errors.New("organization slug is required")
	}
	description := strings.TrimSpace(input.Description)

	policy, err := s.GetSecurityPolicyForOrganization(ctx, currentUser.Organization.ID)
	if err != nil {
		return User{}, "", err
	}
	seed, err := s.newOwnerSeed(currentUser, input.Password, policy)
	if err != nil {
		return User{}, "", err
	}
	user, sessionToken, _, err := s.createOrganizationShell(ctx, createOrganizationShellInput{
		Name: name, Slug: slug, Description: description, Seed: seed, Policy: policy, Request: r,
	})
	return user, sessionToken, err
}

// PrepareOrganizationEnrollment applies copied MFA requirements before exposing
// the new owner's session. The creator's existing account stays signed in.
func (s *Service) PrepareOrganizationEnrollment(ctx context.Context, userID, sessionToken string) (string, error) {
	principal, err := s.currentPrincipal(ctx, sessionToken)
	if err != nil {
		return "", err
	}
	if principal.UserID != userID {
		return "", ErrUnauthorized
	}
	requirement, err := s.requiresMFAEnrollment(ctx, userID)
	if err != nil {
		return "", err
	}
	if !requirement.Required {
		return "", nil
	}
	enrollment, err := s.createMFAEnrollmentToken(ctx, userID, AdminPath(ctx, ""))
	if err != nil {
		return "", err
	}
	if err = s.Logout(ctx, sessionToken); err != nil {
		return "", err
	}
	return enrollment, nil
}
