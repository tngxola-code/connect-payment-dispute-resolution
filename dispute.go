package dispute

import (
	"errors"
	"sync"
)

type Outcome string

const (
	Pending  Outcome = "pending"
	Credited Outcome = "credited"
	Reversed Outcome = "reversed"
	Review   Outcome = "manual_review"
)

type Evidence struct {
	ID      string
	Version uint64
	Outcome Outcome
}

type AuditEntry struct {
	Evidence    Evidence
	Disposition string
}

type Case struct {
	Reference string
	Owner     string
	Outcome   Outcome
	Audit     []AuditEntry
	latest    uint64
	events    map[string]Evidence
}

type Service struct {
	mu    sync.Mutex
	cases map[string]*Case
}

func NewService() *Service {
	return &Service{cases: make(map[string]*Case)}
}

// Escalate returns the active missing-transfer case. created identifies the
// single call responsible for the creation event within this process.
func (s *Service) Escalate(reference string) (value Case, created bool, err error) {
	if reference == "" {
		return Case{}, false, errors.New("transaction reference is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current, exists := s.cases[reference]
	if !exists {
		current = &Case{Reference: reference, Owner: "Payments Operations", Outcome: Pending, events: make(map[string]Evidence)}
		s.cases[reference] = current
	}
	return snapshot(current), !exists, nil
}

// Observe accepts evidence from a simulated settlement authority. The
// version is assigned by that authority, independently of arrival order.
func (s *Service) Observe(reference string, evidence Evidence) (Case, error) {
	if evidence.ID == "" || evidence.Version == 0 {
		return Case{}, errors.New("evidence ID and positive version are required")
	}
	switch evidence.Outcome {
	case Pending, Credited, Reversed:
	default:
		return Case{}, errors.New("unsupported observation")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current, exists := s.cases[reference]
	if !exists {
		return Case{}, errors.New("unknown dispute")
	}
	if previous, seen := current.events[evidence.ID]; seen {
		if previous != evidence {
			return Case{}, errors.New("evidence ID reused with different content")
		}
		return snapshot(current), nil
	}
	current.events[evidence.ID] = evidence
	disposition := "applied"
	switch {
	case evidence.Version < current.latest:
		disposition = "stale"
	case current.Outcome == Review:
		disposition = "review_required"
	case current.latest != 0 && evidence.Version == current.latest && evidence.Outcome != current.Outcome:
		disposition = "conflict"
		current.Outcome = Review
	case current.Outcome != Pending && evidence.Outcome != current.Outcome:
		disposition = "conflict"
		current.Outcome = Review
	default:
		current.Outcome = evidence.Outcome
	}
	if evidence.Version > current.latest {
		current.latest = evidence.Version
	}
	current.Audit = append(current.Audit, AuditEntry{Evidence: evidence, Disposition: disposition})
	return snapshot(current), nil
}

func snapshot(current *Case) Case {
	value := *current
	value.Audit = append([]AuditEntry(nil), current.Audit...)
	value.events = nil
	return value
}
