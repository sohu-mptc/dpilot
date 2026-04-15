package nodeengine

import (
	"errors"
	"testing"

	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/base"
)

// nrFakeNode implements base.BaseNode for tests (name prefixed to avoid collisions)
type nrFakeNode struct {
	id     string
	runCnt int
	err    error
}

func (f *nrFakeNode) GetId() string                  { return f.id }
func (f *nrFakeNode) GetNodeType() constant.NodeType { return constant.Start }
func (f *nrFakeNode) GetTitle() string               { return "fake" }
func (f *nrFakeNode) Run() error {
	f.runCnt++
	return f.err
}

// nrFakePostRunner captures the callback parameters (name prefixed to avoid collisions)
type nrFakePostRunner struct {
	called    bool
	jobId     string
	taskId    int64
	nodeParam base.BaseNode
}

func (f *nrFakePostRunner) WorkflowPostRun(jobId string, taskId int64, node base.BaseNode) {
	f.called = true
	f.jobId = jobId
	f.taskId = taskId
	f.nodeParam = node
}

func TestNodeRunner_Run_Success(t *testing.T) {
	node := &nrFakeNode{id: "node-1", err: nil}
	post := &nrFakePostRunner{}
	r := NewNodeRunner("job-123", 42, node, post)
	// Run should call node.Run and then post.WorkflowPostRun
	r.Run()
	if node.runCnt != 1 {
		t.Fatalf("expected node.Run to be called once, got %d", node.runCnt)
	}
	if !post.called {
		t.Fatalf("expected post runner to be called")
	}
	if post.jobId != "job-123" || post.taskId != 42 {
		t.Fatalf("unexpected post runner params jobId=%s taskId=%d", post.jobId, post.taskId)
	}
	if post.nodeParam != node {
		t.Fatalf("post runner node param mismatch")
	}
}

func TestNodeRunner_Run_Error(t *testing.T) {
	node := &nrFakeNode{id: "node-err", err: errors.New("boom")}
	post := &nrFakePostRunner{}
	r := NewNodeRunner("job-err", 7, node, post)
	// Run should call node.Run and still call post.WorkflowPostRun even when node.Run returns error
	r.Run()
	if node.runCnt != 1 {
		t.Fatalf("expected node.Run to be called once, got %d", node.runCnt)
	}
	if !post.called {
		t.Fatalf("expected post runner to be called even when node.Run errors")
	}
	if post.jobId != "job-err" || post.taskId != 7 {
		t.Fatalf("unexpected post runner params jobId=%s taskId=%d", post.jobId, post.taskId)
	}
}
