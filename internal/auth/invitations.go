package auth

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

type PendingInvitation struct {
	UserID    string     `json:"user_id"`
	Email     string     `json:"email"`
	Name      string     `json:"name"`
	IsOwner   bool       `json:"is_owner"`
	Spaces    []string   `json:"spaces"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

func (s *Service) PendingInvitations(ctx context.Context, token string) ([]PendingInvitation, error) {
	owner, err := s.CurrentUser(ctx, token)
	if err != nil {
		return nil, err
	}
	if !owner.IsOwner {
		return nil, ErrUnauthorized
	}
	rows, err := s.db.QueryContext(ctx, `SELECT u.id,u.email,u.name,u.is_owner,(SELECT MAX(expires_at) FROM organization_invitations WHERE user_id=u.id AND consumed_at IS NULL) FROM users u WHERE organization_id=$1 AND invitation_pending ORDER BY email`, owner.Organization.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PendingInvitation{}
	for rows.Next() {
		var v PendingInvitation
		v.Spaces = []string{}
		if err = rows.Scan(&v.UserID, &v.Email, &v.Name, &v.IsOwner, &v.ExpiresAt); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	for i := range out {
		spaces, e := s.db.QueryContext(ctx, `SELECT sp.name || ' (' || sm.role || ')' FROM space_members sm JOIN spaces sp ON sp.id=sm.space_id WHERE sm.user_id=$1 ORDER BY sp.name`, out[i].UserID)
		if e != nil {
			return nil, e
		}
		for spaces.Next() {
			var name string
			if e = spaces.Scan(&name); e != nil {
				spaces.Close()
				return nil, e
			}
			out[i].Spaces = append(out[i].Spaces, name)
		}
		e = spaces.Err()
		spaces.Close()
		if e != nil {
			return nil, e
		}
	}
	return out, nil
}

func (s *Service) IssueInvitation(ctx context.Context, token, userID string) (string, string, string, error) {
	owner, err := s.CurrentUser(ctx, token)
	if err != nil {
		return "", "", "", err
	}
	if !owner.IsOwner {
		return "", "", "", ErrUnauthorized
	}
	var email string
	if err = s.db.QueryRowContext(ctx, `SELECT email FROM users WHERE id=$1 AND organization_id=$2 AND invitation_pending`, userID, owner.Organization.ID).Scan(&email); err != nil {
		return "", "", "", ErrUnauthorized
	}
	raw, err := randomToken()
	if err != nil {
		return "", "", "", err
	}
	id, err := randomID("inv")
	if err != nil {
		return "", "", "", err
	}
	link, err := s.AccountURL(ctx, owner.Organization.ID, "accept-invitation/"+raw)
	if err != nil {
		return "", "", "", err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", "", "", err
	}
	defer tx.Rollback()
	// Serialize resends so exactly one invitation remains usable.
	if err = tx.QueryRowContext(ctx, `SELECT email FROM users WHERE id=$1 AND invitation_pending FOR UPDATE`, userID).Scan(&email); err != nil {
		return "", "", "", err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE organization_invitations SET consumed_at=NOW() WHERE user_id=$1 AND consumed_at IS NULL`, userID); err != nil {
		return "", "", "", err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO organization_invitations(id,user_id,token_hash,expires_at) VALUES($1,$2,$3,$4)`, id, userID, hashToken(raw), time.Now().UTC().Add(7*24*time.Hour)); err != nil {
		return "", "", "", err
	}
	if err = tx.Commit(); err != nil {
		return "", "", "", err
	}
	return email, owner.Organization.Name, link, nil
}

func (s *Service) RevokeInvitation(ctx context.Context, token, userID string) error {
	owner, err := s.CurrentUser(ctx, token)
	if err != nil {
		return err
	}
	if !owner.IsOwner {
		return ErrUnauthorized
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM users WHERE id=$1 AND organization_id=$2 AND invitation_pending`, userID, owner.Organization.ID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return ErrUnauthorized
	}
	return nil
}

type InvitationDetails struct {
	Organization OrganizationSummary `json:"organization"`
	Email        string              `json:"email"`
	Name         string              `json:"name"`
	Policy       SecurityPolicy      `json:"policy"`
}

func (s *Service) InvitationDetails(ctx context.Context, raw string) (InvitationDetails, error) {
	var v InvitationDetails
	var orgID string
	err := s.db.QueryRowContext(ctx, `SELECT u.organization_id,u.email,u.name FROM organization_invitations i JOIN users u ON u.id=i.user_id WHERE i.token_hash=$1 AND i.consumed_at IS NULL AND i.expires_at>NOW() AND u.invitation_pending`, hashToken(raw)).Scan(&orgID, &v.Email, &v.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrUnauthorized
	}
	if err != nil {
		return v, err
	}
	if err = CheckOrganization(ctx, orgID); err != nil {
		return v, err
	}
	v.Organization, err = s.organizationByID(ctx, orgID)
	if err != nil {
		return v, err
	}
	v.Policy, err = s.GetSecurityPolicyForOrganization(ctx, orgID)
	return v, err
}

func (s *Service) AcceptInvitation(ctx context.Context, raw, password string) error {
	details, err := s.InvitationDetails(ctx, raw)
	if err != nil {
		return err
	}
	if err = validatePasswordPolicy(details.Policy, password); err != nil {
		return err
	}
	hash, algo, err := s.hasher.Hash(password)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var userID string
	err = tx.QueryRowContext(ctx, `UPDATE organization_invitations SET consumed_at=NOW() WHERE token_hash=$1 AND consumed_at IS NULL AND expires_at>NOW() RETURNING user_id`, hashToken(raw)).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrUnauthorized
	}
	if err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `UPDATE users SET password_hash=$2,password_algo=$3,invitation_pending=FALSE,email_verified=TRUE,updated_at=NOW() WHERE id=$1 AND invitation_pending`, userID, hash, algo)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return ErrUnauthorized
	}
	if _, err = tx.ExecContext(ctx, `UPDATE organization_invitations SET consumed_at=NOW() WHERE user_id=$1 AND consumed_at IS NULL`, userID); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE space_members SET joined_at=NOW() WHERE user_id=$1`, userID); err != nil {
		return err
	}
	return tx.Commit()
}
