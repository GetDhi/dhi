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
