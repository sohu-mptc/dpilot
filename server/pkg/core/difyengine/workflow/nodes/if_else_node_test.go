package nodes

import (
	"errors"
	"testing"

	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
	difymodels2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	dNodes "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels/nodes"
	context2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/logic/conditionnode"
)

// fake runner for testing
type fakeIfElseRunner struct {
	caseId string
	err    error
}

func (f *fakeIfElseRunner) Compare() (string, error) { return f.caseId, f.err }

func TestIfElseNode_RunNode_NoIfElseData_Error(t *testing.T) {
	ctx := &context2.WorkflowContext{RunId: "r1", Workflow: &difymodels2.Workflow{AppId: "app"}}
	g := &difymodels2.GraphNode{Id: "n1", Data: &difymodels2.GraphNodeDataUnion{Type: constant.IfElse.String(), IfElseData: nil}}
	node := NewIfElseNode(ctx, g)
	ne := context2.NewNodeExecution(ctx.Workflow.AppId, g.Id, g.Id, ctx.RunId, constant.IfElse)

	if err := node.RunNode(ne); err == nil {
		t.Fatalf("expected error when IfElseData is nil")
	}
}

func TestIfElseNode_RunNode_RunnerError_Propagated(t *testing.T) {
	orig := conditionnode.NewIfElseRunnerFn
	defer func() { conditionnode.NewIfElseRunnerFn = orig }()

	conditionnode.NewIfElseRunnerFn = func(ctx *context2.WorkflowContext, params *dNodes.GraphIfElseNodeData) conditionnode.IfElseRunnerInterface {
		return &fakeIfElseRunner{caseId: "", err: errors.New("runner fail")}
	}

	ctx := &context2.WorkflowContext{RunId: "r2", Workflow: &difymodels2.Workflow{AppId: "app"}}
	g := &difymodels2.GraphNode{Id: "n2", Data: &difymodels2.GraphNodeDataUnion{Type: constant.IfElse.String(), IfElseData: &dNodes.GraphIfElseNodeData{}}}
	node := NewIfElseNode(ctx, g)
	ne := context2.NewNodeExecution(ctx.Workflow.AppId, g.Id, g.Id, ctx.RunId, constant.IfElse)

	if err := node.RunNode(ne); err == nil {
		t.Fatalf("expected error from runner to be returned")
	}
}

func TestIfElseNode_RunNode_NoCaseSelected_OutputsFalse(t *testing.T) {
	orig := conditionnode.NewIfElseRunnerFn
	defer func() { conditionnode.NewIfElseRunnerFn = orig }()

	conditionnode.NewIfElseRunnerFn = func(ctx *context2.WorkflowContext, params *dNodes.GraphIfElseNodeData) conditionnode.IfElseRunnerInterface {
		return &fakeIfElseRunner{caseId: "", err: nil}
	}

	ctx := &context2.WorkflowContext{RunId: "r3", Workflow: &difymodels2.Workflow{AppId: "app"}}
	g := &difymodels2.GraphNode{Id: "n3", Data: &difymodels2.GraphNodeDataUnion{Type: constant.IfElse.String(), IfElseData: &dNodes.GraphIfElseNodeData{}}}
	node := NewIfElseNode(ctx, g)
	ne := context2.NewNodeExecution(ctx.Workflow.AppId, g.Id, g.Id, ctx.RunId, constant.IfElse)

	if err := node.RunNode(ne); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if ne.Outputs["result"] != false {
		t.Fatalf("expected result=false, got %v", ne.Outputs["result"])
	}
	if ne.Outputs["selected_case_id"] != "false" {
		t.Fatalf("expected selected_case_id=false, got %v", ne.Outputs["selected_case_id"])
	}
}

func TestIfElseNode_RunNode_CaseSelected_OutputsTrue(t *testing.T) {
	orig := conditionnode.NewIfElseRunnerFn
	defer func() { conditionnode.NewIfElseRunnerFn = orig }()

	conditionnode.NewIfElseRunnerFn = func(ctx *context2.WorkflowContext, params *dNodes.GraphIfElseNodeData) conditionnode.IfElseRunnerInterface {
		return &fakeIfElseRunner{caseId: "case-1", err: nil}
	}

	ctx := &context2.WorkflowContext{RunId: "r4", Workflow: &difymodels2.Workflow{AppId: "app"}}
	g := &difymodels2.GraphNode{Id: "n4", Data: &difymodels2.GraphNodeDataUnion{Type: constant.IfElse.String(), IfElseData: &dNodes.GraphIfElseNodeData{}}}
	node := NewIfElseNode(ctx, g)
	ne := context2.NewNodeExecution(ctx.Workflow.AppId, g.Id, g.Id, ctx.RunId, constant.IfElse)

	if err := node.RunNode(ne); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if ne.Outputs["result"] != true {
		t.Fatalf("expected result=true, got %v", ne.Outputs["result"])
	}
	if ne.Outputs["selected_case_id"] != "case-1" {
		t.Fatalf("expected selected_case_id=case-1, got %v", ne.Outputs["selected_case_id"])
	}
}
