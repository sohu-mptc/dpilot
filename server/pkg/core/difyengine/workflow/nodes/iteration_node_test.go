package nodes

import (
	"errors"
	"testing"

	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
	difymodels2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels/nodes"
	context2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/logic/foreachnode"
)

// fake runner implementing the IterationRunnerInterface
type fakeIterationRunner struct {
	result []any
	err    error
}

func (f *fakeIterationRunner) DoIteration() ([]any, error) { return f.result, f.err }

func TestIterationNode_RunNode_Success(t *testing.T) {
	orig := foreachnode.NewIterationRunnerFn
	defer func() { foreachnode.NewIterationRunnerFn = orig }()

	foreachnode.NewIterationRunnerFn = func(_ *nodes.GraphIterationNodeData, _ *context2.WorkflowContext, _ *difymodels2.GraphNode) foreachnode.IterationRunnerInterface {
		return &fakeIterationRunner{result: []any{"a", 1, true}, err: nil}
	}

	ctx := &context2.WorkflowContext{RunId: "r1", Workflow: &difymodels2.Workflow{AppId: "app"}}
	g := &difymodels2.GraphNode{Id: "nid", Data: &difymodels2.GraphNodeDataUnion{Type: constant.Iteration.String(), IterationData: &nodes.GraphIterationNodeData{}}}
	node := NewIterationNode(ctx, g)
	ne := context2.NewNodeExecution(ctx.Workflow.AppId, g.Id, g.Id, ctx.RunId, constant.Iteration)

	if err := node.RunNode(ne); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if out, ok := ne.Outputs["output"]; !ok {
		t.Fatalf("expected output key in outputs")
	} else {
		arr := out.([]any)
		if len(arr) != 3 {
			t.Fatalf("expected 3 elements, got %d", len(arr))
		}
	}
}

func TestIterationNode_RunNode_Error(t *testing.T) {
	orig := foreachnode.NewIterationRunnerFn
	defer func() { foreachnode.NewIterationRunnerFn = orig }()

	foreachnode.NewIterationRunnerFn = func(_ *nodes.GraphIterationNodeData, _ *context2.WorkflowContext, _ *difymodels2.GraphNode) foreachnode.IterationRunnerInterface {
		return &fakeIterationRunner{result: nil, err: errors.New("iter fail")}
	}

	ctx := &context2.WorkflowContext{RunId: "r2", Workflow: &difymodels2.Workflow{AppId: "app"}}
	g := &difymodels2.GraphNode{Id: "nid2", Data: &difymodels2.GraphNodeDataUnion{Type: constant.Iteration.String(), IterationData: &nodes.GraphIterationNodeData{}}}
	node := NewIterationNode(ctx, g)
	ne := context2.NewNodeExecution(ctx.Workflow.AppId, g.Id, g.Id, ctx.RunId, constant.Iteration)

	if err := node.RunNode(ne); err == nil {
		t.Fatalf("expected error, got nil")
	}
}
