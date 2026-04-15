package nodes

import (
	"errors"
	"testing"

	constant2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
	difymodels2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	context2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
)

// fake runner that records invocation and optionally returns an error
type fakeRunner struct {
	called bool
	saved  *context2.NodeExecution
	err    error
}

func (f *fakeRunner) RunNode(nodeExec *context2.NodeExecution) error {
	f.called = true
	f.saved = nodeExec
	if f.err != nil {
		return f.err
	}
	// populate outputs to simulate success
	nodeExec.Outputs = map[string]any{"ok": true}
	return nil
}

// runner that panics
type panicRunner struct{}

func (p *panicRunner) RunNode(nodeExec *context2.NodeExecution) error {
	panic(errors.New("panic test"))
}

func makeCtx() *context2.WorkflowContext {
	return &context2.WorkflowContext{
		RunId:        "run-1",
		Workflow:     &difymodels2.Workflow{AppId: "app-1"},
		NodeExecMaps: make(map[string]*context2.NodeExecution),
	}
}

func makeGraphNode(id string) *difymodels2.GraphNode {
	return &difymodels2.GraphNode{
		Id:   id,
		Data: &difymodels2.GraphNodeDataUnion{Type: "test", Title: "t"},
	}
}

func TestBaseNodeImpl_Run_Success(t *testing.T) {
	ctx := makeCtx()
	runner := &fakeRunner{}
	node := makeGraphNode("nid-success")
	b := &BaseNodeImpl{nodeType: constant2.Start, ctx: ctx, graphNode: node, NodeRunner: runner}

	err := b.Run()
	if err != nil {
		t.Fatalf("expected nil error on success, got %v", err)
	}
	// runner should have been called
	if !runner.called {
		t.Fatalf("expected RunNode to be called")
	}
	// ctx should have a NodeExecution with succeeded status
	ne, ok := ctx.NodeExecMaps[node.Id]
	if !ok {
		t.Fatalf("expected NodeExecMaps to contain node id")
	}
	if ne.Status != constant2.NodeExecutionSucceeded {
		t.Fatalf("expected status succeeded, got %v", ne.Status)
	}
	if ne.Error != nil {
		t.Fatalf("expected no error stored in NodeExecution, got %v", ne.Error)
	}
	// outputs populated
	if val, found := ne.Outputs["ok"]; !found || val != true {
		t.Fatalf("expected outputs to contain ok=true, got %v", ne.Outputs)
	}
}

func TestBaseNodeImpl_Run_RunNodeError(t *testing.T) {
	ctx := makeCtx()
	runner := &fakeRunner{err: errors.New("runner-err")}
	node := makeGraphNode("nid-err")
	b := &BaseNodeImpl{nodeType: constant2.Start, ctx: ctx, graphNode: node, NodeRunner: runner}

	err := b.Run()
	if err == nil {
		t.Fatalf("expected error when RunNode returns error")
	}
	// NodeExecution should be recorded in the context, but implementation does not mark it failed here
	ne, ok := ctx.NodeExecMaps[node.Id]
	if !ok {
		t.Fatalf("expected NodeExecMaps to contain node id")
	}
	// implementation leaves status as running and does not set Error when RunNode returns error
	if ne.Status != constant2.NodeExecutionRunning {
		t.Fatalf("expected status running (not failed) since implementation doesn't set failed on RunNode error, got %v", ne.Status)
	}
	if ne.Error != nil {
		t.Fatalf("expected NodeExecution.Error to be nil (implementation does not set it on RunNode error), got %v", ne.Error)
	}
}

func TestBaseNodeImpl_Run_PanicRecovered(t *testing.T) {
	ctx := makeCtx()
	runner := &panicRunner{}
	node := makeGraphNode("nid-panic")
	b := &BaseNodeImpl{nodeType: constant2.Start, ctx: ctx, graphNode: node, NodeRunner: runner}

	// should not panic
	err := b.Run()
	if err != nil {
		t.Fatalf("expected no error returned when RunNode panics, got %v", err)
	}
	// NodeExecution should be recorded with failed status and error set
	ne, ok := ctx.NodeExecMaps[node.Id]
	if !ok {
		t.Fatalf("expected NodeExecMaps to contain node id")
	}
	if ne.Status != constant2.NodeExecutionFailed {
		t.Fatalf("expected status failed after panic, got %v", ne.Status)
	}
	if ne.Error == nil {
		t.Fatalf("expected NodeExecution.Error to be set after panic, got nil")
	}
}
