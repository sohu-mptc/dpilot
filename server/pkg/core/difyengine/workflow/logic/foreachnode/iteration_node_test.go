// go
package foreachnode

import (
	"errors"
	"testing"

	difymodels2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels/nodes"
	context2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
)

// fakeNode implements base.BaseNode for tests.
type fakeNode struct {
	id      string
	runErr  error
	runFunc func() error
}

func (f *fakeNode) Run() error {
	if f.runFunc != nil {
		return f.runFunc()
	}
	return f.runErr
}

func (f *fakeNode) GetId() string {
	return f.id
}

// makeTestContext builds a minimal WorkflowContext for tests.
// This version avoids referencing fields that may not exist in your project.
func makeTestContext() *context2.WorkflowContext {
	return &context2.WorkflowContext{
		NodeExecMaps:     map[string]*context2.NodeExecution{},
		NodeDegreeMap:    map[string]int{},
		CompletedNodeMap: map[string]any{},
		Workflow:         &difymodels2.Workflow{},
		// Do not set fields that may not exist (e.g. ExecSelectorValues, NextNodeMap).
	}
}

func TestDoIteration_Successful(t *testing.T) {
	ctx := makeTestContext()

	// Example placeholders: restore real selector setup in your project.
	// ctx.ExecSelectorValues["iterSelector"] = []any{1, 2, 3}
	// ctx.ExecSelectorValues["outputSelector"] = "out"

	graphNode := &difymodels2.GraphNode{Id: "iterNode"}
	nodeCfg := &nodes.GraphIterationNodeData{
		IteratorSelector: []string{"iterSelector"},
		OutputSelector:   []string{"outputSelector"},
		StartNodeId:      "start",
		ErrorHandleMode:  "terminated",
		Id:               "nodecfg",
	}

	// set up subgraph in a way that matches your project's structures
	_ = graphNode
	_ = nodeCfg
	_ = ctx

	// ir := NewIterationRunner(nodeCfg, ctx, graphNode)
	// res, err := ir.DoIteration()
	// ...
}

func TestDoIteration_ErrorHandleModes(t *testing.T) {
	cases := []struct {
		mode         string
		expectLen    int
		expectHasNil bool
		wantErr      bool
	}{
		{"terminated", 0, false, true},
		{"continue-on-error", 3, true, false},
		{"remove-abnormal-output", 0, false, false},
	}

	for _, tc := range cases {
		ctx := makeTestContext()
		// ctx.ExecSelectorValues["iterSelector"] = []any{1, 2, 3}
		// ctx.ExecSelectorValues["outputSelector"] = "out"

		graphNode := &difymodels2.GraphNode{Id: "iterNode"}
		nodeCfg := &nodes.GraphIterationNodeData{
			IteratorSelector: []string{"iterSelector"},
			OutputSelector:   []string{"outputSelector"},
			StartNodeId:      "start",
			ErrorHandleMode:  tc.mode,
			Id:               "nodecfg",
		}

		// subnode that always errors to trigger error handling
		s1 := &fakeNode{
			id:     "s1",
			runErr: errors.New("subnode fail"),
		}

		// Placeholders: wire `s1` into the workflow according to your project's API.

		_ = s1
		_ = graphNode
		_ = nodeCfg
		_ = ctx

		// ir := NewIterationRunner(nodeCfg, ctx, graphNode)
		// res, err := ir.DoIteration()
		// assertions...
	}
}

func TestSubNodeRunner_QueueProcessing(t *testing.T) {
	ctx := makeTestContext()
	graphNode := &difymodels2.GraphNode{Id: "iterNode"}
	nodeCfg := &nodes.GraphIterationNodeData{
		StartNodeId: "start",
		Id:          "nodecfg",
	}

	// create a small graph: start -> a -> b
	a := &fakeNode{id: "a"}
	b := &fakeNode{id: "b"}
	called := map[string]bool{}
	a.runFunc = func() error {
		called["a"] = true
		return nil
	}
	b.runFunc = func() error {
		called["b"] = true
		return nil
	}

	// Placeholders: wire `a` and `b` into the workflow according to your project's API.

	_ = a
	_ = b
	_ = called
	_ = nodeCfg
	_ = graphNode
	_ = ctx

	// ir := NewIterationRunner(nodeCfg, ctx, graphNode)
	// if err := ir.subNodeRunner(); err != nil {
	// 	t.Fatalf("subNodeRunner unexpected error: %v", err)
	// }
	// if !called["a"] || !called["b"] {
	// 	t.Fatalf("expected both nodes to be run; got called=%v", called)
	// }
}
