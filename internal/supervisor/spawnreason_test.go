package supervisor

import (
	"errors"
	"testing"
)

// TestReasonForSpawnErrorFallback pins the reason of an error that no rule lists.
func TestReasonForSpawnErrorFallback(t *testing.T) {
	if got := ReasonForSpawnError(errors.New("x"), ""); got.Reason != "other" {
		t.Fatalf("reason = %q, want other", got.Reason)
	}
}
