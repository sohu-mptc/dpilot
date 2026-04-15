package nodes_test

import (
	"testing"

	constant2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
	difymodels2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	dNodes "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels/nodes"
	context2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
	nodesPkg "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/nodes"
)

func TestEndNode_RunNode_NoOutputs_ReturnsNil(t *testing.T) {
	ctx := &context2.WorkflowContext{
		RunId: "run1",
		Workflow: &difymodels2.Workflow{
			AppId: "app1",
		},
	}

	graphNode := &difymodels2.GraphNode{
		Id: "n1",
		Data: &difymodels2.GraphNodeDataUnion{
			Type:    constant2.End.String(),
			EndData: &dNodes.GraphEndNodeData{Outputs: nil},
		},
	}

	node := nodesPkg.NewEndNode(ctx, graphNode)
	nodeExec := context2.NewNodeExecution("app1", graphNode.Id, graphNode.Id, ctx.RunId, constant2.End)

	if err := node.RunNode(nodeExec); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if nodeExec.Outputs != nil {
		t.Fatalf("expected nil outputs, got %v", nodeExec.Outputs)
	}
}

func TestEndNode_RunNode_InvalidValueSelector_ReturnsError(t *testing.T) {
	ctx := &context2.WorkflowContext{
		RunId: "run2",
		Workflow: &difymodels2.Workflow{
			AppId: "app2",
		},
	}

	graphNode := &difymodels2.GraphNode{
		Id: "n2",
		Data: &difymodels2.GraphNodeDataUnion{
			Type: constant2.End.String(),
			EndData: &dNodes.GraphEndNodeData{Outputs: []*dNodes.GraphEndNodeDataOutput{
				{Variable: "v1", ValueSelector: []any{"only_one"}},
			}},
		},
	}

	node := nodesPkg.NewEndNode(ctx, graphNode)
	nodeExec := context2.NewNodeExecution("app2", graphNode.Id, graphNode.Id, ctx.RunId, constant2.End)

	err := node.RunNode(nodeExec)
	if err == nil {
		t.Fatal("expected error for invalid value_selector, got nil")
	}
	if nodeExec.Status != constant2.NodeExecutionFailed {
		t.Fatalf("expected node execution to be failed, got status %v", nodeExec.Status)
	}
}

func TestEndNode_RunNode_MissingVariable_ReturnsError(t *testing.T) {
	ctx := &context2.WorkflowContext{
		RunId: "run3",
		Workflow: &difymodels2.Workflow{
			AppId: "app3",
		},
		NodeExecMaps: make(map[string]*context2.NodeExecution),
	}

	graphNode := &difymodels2.GraphNode{
		Id: "n3",
		Data: &difymodels2.GraphNodeDataUnion{
			Type: constant2.End.String(),
			EndData: &dNodes.GraphEndNodeData{Outputs: []*dNodes.GraphEndNodeDataOutput{
				{Variable: "v2", ValueSelector: []any{"otherNode", "var1"}},
			}},
		},
	}

	node := nodesPkg.NewEndNode(ctx, graphNode)
	nodeExec := context2.NewNodeExecution("app3", graphNode.Id, graphNode.Id, ctx.RunId, constant2.End)

	err := node.RunNode(nodeExec)
	if err == nil {
		t.Fatal("expected error for missing variable, got nil")
	}
	if nodeExec.Status != constant2.NodeExecutionFailed {
		t.Fatalf("expected node execution to be failed, got status %v", nodeExec.Status)
	}
}

func TestEndNode_RunNode_Success(t *testing.T) {
	ctx := &context2.WorkflowContext{
		RunId: "run4",
		Workflow: &difymodels2.Workflow{
			AppId: "app4",
		},
		NodeExecMaps: make(map[string]*context2.NodeExecution),
	}

	// prepare source node execution that contains the variable
	srcNodeExec := context2.NewNodeExecution("app4", "srcNode", "srcNode", ctx.RunId, constant2.Code)
	srcNodeExec.Outputs = map[string]any{"out": "value-out"}
	ctx.NodeExecMaps["srcNode"] = srcNodeExec

	graphNode := &difymodels2.GraphNode{
		Id: "n4",
		Data: &difymodels2.GraphNodeDataUnion{
			Type: constant2.End.String(),
			EndData: &dNodes.GraphEndNodeData{Outputs: []*dNodes.GraphEndNodeDataOutput{
				{Variable: "final", ValueSelector: []any{"srcNode", "out"}},
			}},
		},
	}

	node := nodesPkg.NewEndNode(ctx, graphNode)
	nodeExec := context2.NewNodeExecution("app4", graphNode.Id, graphNode.Id, ctx.RunId, constant2.End)

	err := node.RunNode(nodeExec)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if nodeExec.Outputs == nil {
		t.Fatalf("expected outputs to be set, got nil")
	}
	if nodeExec.Outputs["final"] != "value-out" {
		t.Fatalf("expected final output value-out, got %v", nodeExec.Outputs["final"])
	}
	if nodeExec.Outputs["app_id"] != ctx.Workflow.AppId {
		t.Fatalf("expected app_id %s, got %v", ctx.Workflow.AppId, nodeExec.Outputs["app_id"])
	}
	if nodeExec.Outputs["workflow_run_id"] != ctx.RunId {
		t.Fatalf("expected workflow_run_id %s, got %v", ctx.RunId, nodeExec.Outputs["workflow_run_id"])
	}
}
