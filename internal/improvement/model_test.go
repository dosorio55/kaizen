package improvement

import "testing"

func TestValidStatus(t *testing.T) {
	valid := []string{
		StatusPending,
		StatusTriaged,
		StatusEvaluated,
		StatusNeedsRevision,
		StatusApproved,
		StatusApplied,
		StatusRejected,
		StatusSuperseded,
	}
	for _, s := range valid {
		if !ValidStatus(s) {
			t.Errorf("ValidStatus(%q) = false, want true", s)
		}
	}

	invalid := []string{"", "pending", "PENDIENTE", "applied", "unknown", "done"}
	for _, s := range invalid {
		if ValidStatus(s) {
			t.Errorf("ValidStatus(%q) = true, want false", s)
		}
	}
}
