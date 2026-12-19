package memberlist

import (
	"fmt"
	"net"
	"testing"

	"github.com/shubhaankar/synctest/orchestrator"
	"github.com/shubhaankar/synctest/psearch/harness"
)

type controlTB interface {
	Fatalf(string, ...any)
}

func failedRemoteClassification(t controlTB) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{"nil error", nil, false},
		{"normal error", fmt.Errorf(""), false},
		{"net.OpError for file", &net.OpError{Net: "file"}, false},
		{"net.OpError for udp", &net.OpError{Net: "udp"}, false},
		{"net.OpError for udp4", &net.OpError{Net: "udp4"}, false},
		{"net.OpError for udp6", &net.OpError{Net: "udp6"}, false},
		{"net.OpError for tcp", &net.OpError{Net: "tcp"}, false},
		{"net.OpError for tcp4", &net.OpError{Net: "tcp4"}, false},
		{"net.OpError for tcp6", &net.OpError{Net: "tcp6"}, false},
		{"net.OpError for tcp with dial", &net.OpError{Net: "tcp", Op: "dial"}, true},
		{"net.OpError for tcp with write", &net.OpError{Net: "tcp", Op: "write"}, true},
		{"net.OpError for tcp with read", &net.OpError{Net: "tcp", Op: "read"}, true},
		{"net.OpError for udp with write", &net.OpError{Net: "udp", Op: "write"}, true},
		{"net.OpError for udp with read", &net.OpError{Net: "udp", Op: "read"}, false},
	}
	for _, test := range tests {
		if actual := failedRemote(test.err); actual != test.expected {
			t.Fatalf("%s: expected %t, got %t", test.name, test.expected, actual)
		}
	}
}

func TestLabRegression(t *testing.T) {
	failedRemoteClassification(t)
}

type controlNode string

func (n controlNode) Addr() string                         { return string(n) }
func (controlNode) Outbox() <-chan *orchestrator.PendingOp { return nil }
func (controlNode) PublicationPolicy() string              { return orchestrator.AttachedPublicationV1 }
func (controlNode) PendingPublications() int               { return 0 }

func TestPsearch(t *testing.T) {
	harness.Tests(t, map[string]func(*testing.T){
		"FailedRemoteClassification": func(t *testing.T) {
			body := harness.NewT(t)
			finished := false
			harness.Run(t, harness.Trial{
				Test:     body,
				Finished: func() bool { return finished },
				Setup: func(o *orchestrator.Orchestrator, _ orchestrator.Recorder) {
					o.AddNode(controlNode("local-control"), func(*testing.T) {
						body.Body(func() { failedRemoteClassification(body) })
						finished = true
					})
				},
			})
		},
	})
}
