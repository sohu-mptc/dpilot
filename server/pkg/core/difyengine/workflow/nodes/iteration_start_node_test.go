package nodes

import (
	"testing"

	constant2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
	difymodels2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	context2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
)

func TestIterationStartNode_RunNode_SetsEmptyOutputs(t *testing.T) {
	// prepare a minimal GraphNode representing an iteration-start node
	graphNode := &difymodels2.GraphNode{
		Id: "node1",
		Data: &difymodels2.GraphNodeDataUnion{
			Type:  constant2.IterationStart.String(),
			Title: "iteration-start",
		},
	}

	workflow := &difymodels2.Workflow{
		AppId: "app1",
		Graph: &difymodels2.GraphModel{
			Nodes: []*difymodels2.GraphNode{graphNode},
			Edges: []*difymodels2.GraphEdge{},
		},
	}

	ctx := context2.NewGraphContext("user1", "run1", "", 0, nil, nil, workflow, nil, NewNodeBuilderImpl())

	node := NewIterationStartNode(ctx, graphNode)

	nodeExec := context2.NewNodeExecution(workflow.AppId, graphNode.Id, graphNode.Data.Title, ctx.RunId, constant2.IterationStart)

	if err := node.RunNode(nodeExec); err != nil {
		t.Fatalf("RunNode returned unexpected error: %v", err)
	}

	if nodeExec.Outputs == nil {
		t.Fatalf("expected Outputs to be initialized, got nil")
	}

	if len(nodeExec.Outputs) != 0 {
		t.Fatalf("expected Outputs to be empty map, got size %d", len(nodeExec.Outputs))
	}
}

func TestIterationStartNode_Run_IntegrationWithBaseNodeImpl(t *testing.T) {
	graphNode := &difymodels2.GraphNode{
		Id: "node1",
		Data: &difymodels2.GraphNodeDataUnion{
			Type:  constant2.IterationStart.String(),
			Title: "iteration-start",
		},
	}

	workflow := &difymodels2.Workflow{
		AppId: "app1",
		Graph: &difymodels2.GraphModel{
			Nodes: []*difymodels2.GraphNode{graphNode},
			Edges: []*difymodels2.GraphEdge{},
		},
	}

	ctx := context2.NewGraphContext("user1", "run1", "", 0, nil, nil, workflow, nil, NewNodeBuilderImpl())

	node := NewIterationStartNode(ctx, graphNode)

	if err := node.Run(); err != nil {
		t.Fatalf("Run returned unexpected error: %v", err)
	}

	nodeExec, found := ctx.NodeExecMaps[graphNode.Id]
	if !found {
		t.Fatalf("expected node execution to be recorded in context.NodeExecMaps")
	}

	if nodeExec.Status != constant2.NodeExecutionSucceeded {
		t.Fatalf("expected node execution status succeeded, got %v", nodeExec.Status)
	}

	if nodeExec.Outputs == nil {
		t.Fatalf("expected Outputs to be initialized, got nil")
	}
}
