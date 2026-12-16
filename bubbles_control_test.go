package memberlist

import (
	"testing"
	"time"

	"github.com/shubhaankar/synctest/orchestrator"
	"github.com/shubhaankar/synctest/psearch/harness"
)

type controlTB interface {
	Fatalf(string, ...any)
}

func gracefulLeaveReaping(t controlTB) {
	nodes := []*nodeState{
		{State: StateDead, StateChange: time.Now().Add(-20 * time.Second)},
		{State: StateAlive, StateChange: time.Now().Add(-20 * time.Second)},
		{State: StateDead, StateChange: time.Now().Add(-10 * time.Second)},
		{State: StateLeft, StateChange: time.Now().Add(-10 * time.Second)},
		{State: StateLeft, StateChange: time.Now().Add(-20 * time.Second)},
		{State: StateAlive, StateChange: time.Now().Add(-20 * time.Second)},
		{State: StateDead, StateChange: time.Now().Add(-20 * time.Second)},
		{State: StateAlive, StateChange: time.Now().Add(-20 * time.Second)},
		{State: StateLeft, StateChange: time.Now().Add(-20 * time.Second)},
	}
	idx := moveDeadNodes(nodes, 15*time.Second)
	if idx != 5 {
		t.Fatalf("bad index")
	}
	for i := 0; i < idx; i++ {
		switch i {
		case 2:
			if nodes[i].State != StateDead {
				t.Fatalf("Bad state %d", i)
			}
		case 3:
			if nodes[i].State != StateLeft {
				t.Fatalf("Bad State %d", i)
			}
		default:
			if nodes[i].State != StateAlive {
				t.Fatalf("Bad state %d", i)
			}
		}
	}
	for i := idx; i < len(nodes); i++ {
		if !nodes[i].DeadOrLeft() {
			t.Fatalf("Bad state %d", i)
		}
	}
}

func TestLabRegression(t *testing.T) {
	gracefulLeaveReaping(t)
}

type controlNode string

func (n controlNode) Addr() string                         { return string(n) }
func (controlNode) Outbox() <-chan *orchestrator.PendingOp { return nil }
func (controlNode) PublicationPolicy() string              { return orchestrator.AttachedPublicationV1 }
func (controlNode) PendingPublications() int               { return 0 }

func TestPsearch(t *testing.T) {
	harness.Tests(t, map[string]func(*testing.T){
		"GracefulLeaveReaping": func(t *testing.T) {
			body := harness.NewT(t)
			finished := false
			harness.Run(t, harness.Trial{
				Test:     body,
				Finished: func() bool { return finished },
				Setup: func(o *orchestrator.Orchestrator, _ orchestrator.Recorder) {
					o.AddNode(controlNode("local-control"), func(*testing.T) {
						body.Body(func() { gracefulLeaveReaping(body) })
						finished = true
					})
				},
			})
		},
	})
}
