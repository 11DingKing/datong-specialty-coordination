package plan_test

import (
	"testing"
	"github.com/11DingKing/datong-specialty-coordination/internal/domain/plan"
)

func TestPlanRejectsPrematureClosureWithoutStateMutation(t *testing.T) {
	p, err := plan.New("huanghua-zone", "spring processing", 2)
	if err != nil {
		t.Fatal(err)
	}
	if p.Status != plan.Draft || p.Version != 1 {
		t.Fatalf("initial plan state: status=%s version=%d", p.Status, p.Version)
	}
	if err := p.Transition(plan.Closed); err == nil {
		t.Fatal("draft plan was closed")
	}
	if p.Status != plan.Draft {
		t.Fatalf("invalid transition changed status to %s", p.Status)
	}
	if p.Version != 1 {
		t.Fatalf("invalid transition changed version to %d", p.Version)
	}
	if err := p.Transition(plan.Active); err != nil {
		t.Fatal(err)
	}
}

