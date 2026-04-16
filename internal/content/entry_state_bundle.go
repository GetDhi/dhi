package content

import (
	"context"

	"dhi/internal/schema"
)

func (s *Service) attachEntryStateBundle(ctx context.Context, currentUserID string, collection schema.Collection, entries []Entry) error {
	if err := s.attachReviewStates(ctx, currentUserID, collection, entries); err != nil {
		return err
	}
	if err := s.attachContributionStates(ctx, collection, entries); err != nil {
		return err
	}
	if err := s.attachWorkflowGovernanceStates(ctx, collection, entries); err != nil {
		return err
	}
	if err := s.attachEditingStates(ctx, currentUserID, entries); err != nil {
		return err
	}
	if err := s.attachDocumentCollabStates(ctx, collection, entries); err != nil {
		return err
	}
	return nil
}
