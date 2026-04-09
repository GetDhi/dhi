package content

import (
	"reflect"
	"testing"
)

func TestNormalizeReviewAssigneeIDs(t *testing.T) {
	got := normalizeReviewAssigneeIDs([]string{" user_b ", "", "user_a", "user_b", "user_c"})
	want := []string{"user_a", "user_b", "user_c"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v want %#v", got, want)
	}
}

func TestApprovalCapableReviewAssigneeCount(t *testing.T) {
	assignees := []ReviewAssignee{
		{UserID: "user_1", CanApprove: true},
		{UserID: "user_2", CanApprove: false},
		{UserID: "user_3", CanApprove: true},
	}

	if got := approvalCapableReviewAssigneeCount(assignees); got != 2 {
		t.Fatalf("got %d want 2", got)
	}
}

func TestShouldDowngradeApprovedReviewState(t *testing.T) {
	if !shouldDowngradeApprovedReviewState("approved", 1, 2) {
		t.Fatal("expected approved state to downgrade when approval count falls below the threshold")
	}
	if shouldDowngradeApprovedReviewState("approved", 2, 2) {
		t.Fatal("expected approved state to remain approved when threshold is met")
	}
	if shouldDowngradeApprovedReviewState("in_review", 0, 2) {
		t.Fatal("expected non-approved states not to downgrade")
	}
}
