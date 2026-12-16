package memberlist

import (
	"io"
	"log"
	"testing"
	"time"

	"github.com/shubhaankar/synctest/orchestrator"
	"github.com/shubhaankar/synctest/psearch/harness"
)

type controlTB interface {
	Fatalf(string, ...any)
}

func resetNodesRetention(t controlTB) {
	c := DefaultLANConfig()
	c.Name = "observer"
	m := &Memberlist{
		config:     c,
		nodeMap:    make(map[string]*nodeState),
		nodeTimers: make(map[string]*suspicion),
		broadcasts: &TransmitLimitedQueue{RetransmitMult: c.RetransmitMult},
		logger:     log.New(io.Discard, "", 0),
	}
	m.broadcasts.NumNodes = m.estNumNodes
	a1 := alive{Node: "test1", Addr: []byte{127, 0, 0, 1}, Incarnation: 1}
	m.aliveNode(&a1, nil, false)
	a2 := alive{Node: "test2", Addr: []byte{127, 0, 0, 2}, Incarnation: 1}
	m.aliveNode(&a2, nil, false)
	a3 := alive{Node: "test3", Addr: []byte{127, 0, 0, 3}, Incarnation: 1}
	m.aliveNode(&a3, nil, false)
	d := dead{Node: "test2", Incarnation: 1}
	m.deadNode(&d)

	m.config.GossipToTheDeadTime = 100 * time.Millisecond
	m.resetNodes()
	if len(m.nodes) != 3 {
		t.Fatalf("Bad length")
	}
	if _, ok := m.nodeMap["test2"]; !ok {
		t.Fatalf("test2 should not be unmapped")
	}

	time.Sleep(200 * time.Millisecond)
	m.resetNodes()
	if len(m.nodes) != 2 {
		t.Fatalf("Bad length")
	}
	if _, ok := m.nodeMap["test2"]; ok {
		t.Fatalf("test2 should be unmapped")
	}
}

func TestLabRegression(t *testing.T) {
	resetNodesRetention(t)
}

type controlNode string

func (n controlNode) Addr() string                         { return string(n) }
func (controlNode) Outbox() <-chan *orchestrator.PendingOp { return nil }
func (controlNode) PublicationPolicy() string              { return orchestrator.AttachedPublicationV1 }
func (controlNode) PendingPublications() int               { return 0 }

func TestPsearch(t *testing.T) {
	harness.Tests(t, map[string]func(*testing.T){
		"ResetNodesRetention": func(t *testing.T) {
			body := harness.NewT(t)
			finished := false
			harness.Run(t, harness.Trial{
				Test:     body,
				Finished: func() bool { return finished },
				Setup: func(o *orchestrator.Orchestrator, _ orchestrator.Recorder) {
					o.AddNode(controlNode("local-control"), func(*testing.T) {
						body.Body(func() { resetNodesRetention(body) })
						finished = true
					})
				},
			})
		},
	})
}
