package nodeengine

import (
	"testing"
	"time"

	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/base"
)

// fake node implementing base.BaseNode
type fakeNode struct {
	id     string
	runCnt int
}

func (f *fakeNode) GetId() string                  { return f.id }
func (f *fakeNode) GetNodeType() constant.NodeType { return constant.Start }
func (f *fakeNode) GetTitle() string               { return "fake" }
func (f *fakeNode) Run() error {
	f.runCnt++
	return nil
}

// fake post runner to capture callback
type fakePostRunner struct {
	ch chan struct{}
}

func (f *fakePostRunner) WorkflowPostRun(jobId string, taskId int64, node base.BaseNode) {
	// signal invocation
	select {
	case f.ch <- struct{}{}:
	default:
	}
}

func TestNewNodeRunEngine_GetTaskCount(t *testing.T) {
	eng := NewNodeRunEngine("test", 1)
	if c := eng.GetTaskCount(); c != 0 {
		t.Fatalf("expected 0 tasks initially, got %d", c)
	}
}

func TestAddOneTask_NilNode_Noop(t *testing.T) {
	eng := NewNodeRunEngine("test-nil", 1)
	eng.Start()
	// initial count
	before := eng.GetTaskCount()
	eng.AddOneTask("job1", 1, nil, nil)
	// small sleep to allow any async activity
	time.Sleep(50 * time.Millisecond)
	after := eng.GetTaskCount()
	if after != before {
		t.Fatalf("expected task count unchanged when adding nil node: before=%d, after=%d", before, after)
	}
}

func TestAddOneTask_ValidNode_ExecutesAndPostRunnerCalled(t *testing.T) {
	eng := NewNodeRunEngine("test-run", 10)
	eng.Start()

	node := &fakeNode{id: "n1"}
	post := &fakePostRunner{ch: make(chan struct{}, 1)}
	// add task
	eng.AddOneTask("job2", 2, node, post)

	// Wait for postRunner to be called, with timeout
	select {
	case <-post.ch:
		// success
	case <-time.After(2 * time.Second):
		t.Fatalf("post runner was not called within timeout")
	}

	// node.Run should have been called at least once
	if node.runCnt == 0 {
		t.Fatalf("expected node.Run to be called, but runCnt=0")
	}
}
