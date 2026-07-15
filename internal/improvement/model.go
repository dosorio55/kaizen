package improvement

import "time"

const (
	StatusPending       = "pendiente"
	StatusTriaged       = "triaged"
	StatusEvaluated     = "evaluada"
	StatusNeedsRevision = "needs_revision"
	StatusApproved      = "aprobada"
	StatusApplied       = "aplicada"
	StatusRejected      = "rechazada"
	StatusSuperseded    = "superseded"
)

var statuses = map[string]struct{}{
	StatusPending:       {},
	StatusTriaged:       {},
	StatusEvaluated:     {},
	StatusNeedsRevision: {},
	StatusApproved:      {},
	StatusApplied:       {},
	StatusRejected:      {},
	StatusSuperseded:    {},
}

type Improvement struct {
	ID          int64     `json:"id"`
	CreatedAt   time.Time `json:"created_at"`
	Observation string    `json:"observation"`
	Desired     string    `json:"desired"`
	Context     string    `json:"context,omitempty"`
	Project     string    `json:"project,omitempty"`
	Agent       string    `json:"agent,omitempty"`
	Session     string    `json:"session,omitempty"`
	Tags        []string  `json:"tags,omitempty"`
	Status      string    `json:"status"`
}

func ValidStatus(status string) bool {
	_, ok := statuses[status]
	return ok
}
