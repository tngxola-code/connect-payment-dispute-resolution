package dispute

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestConcurrentEscalation(t *testing.T) {
	service := NewService()
	var created atomic.Int32
	var workers sync.WaitGroup
	for i := 0; i < 100; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			value, isNew, err := service.Escalate("synthetic-100")
			if err != nil || value.Owner != "Payments Operations" {
				t.Errorf("unexpected case: %+v, %v", value, err)
			}
			if isNew {
				created.Add(1)
			}
		}()
	}
	workers.Wait()
	if got := created.Load(); got != 1 {
		t.Fatalf("created %d cases, want 1", got)
	}
}

func TestLateAndConflictingEvidence(t *testing.T) {
	service := NewService()
	const reference = "synthetic-200"
	_, _, err := service.Escalate(reference)
	if err != nil {
		t.Fatal(err)
	}
	scenarios := []struct {
		event      Evidence
		want       Outcome
		auditCount int
	}{
		{Evidence{"settled", 2, Credited}, Credited, 1},
		{Evidence{"late", 1, Pending}, Credited, 2},
		{Evidence{"late", 1, Pending}, Credited, 2},
		{Evidence{"contradiction", 3, Reversed}, Review, 3},
		{Evidence{"follow-up", 4, Credited}, Review, 4},
	}
	for _, scenario := range scenarios {
		value, err := service.Observe(reference, scenario.event)
		if err != nil || value.Outcome != scenario.want || len(value.Audit) != scenario.auditCount {
			t.Fatalf("%+v: got %+v, %v", scenario.event, value, err)
		}
	}
}
