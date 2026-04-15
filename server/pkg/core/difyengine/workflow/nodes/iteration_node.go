package nodes

import (
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	context2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/logic/foreachnode"
)

type IterationNode struct {
	BaseNodeImpl
}

func NewIterationNode(ctx *context2.WorkflowContext, graphNode *difymodels.GraphNode) *IterationNode {
	node := &IterationNode{
		BaseNodeImpl{
			nodeType:  constant.Iteration,
			ctx:       ctx,
			graphNode: graphNode,
		},
	}
	node.NodeRunner = node
	return node
}

func (m *IterationNode) RunNode(nodeExec *context2.NodeExecution) error {
	// use injectable factory so tests can override the runner
	runner := foreachnode.NewIterationRunnerFn(m.graphNode.Data.IterationData, m.ctx, m.graphNode)
	result, err := runner.DoIteration()
	if err != nil {
		return err
	}

	outputs := make(map[string]any)
	outputs["output"] = result
	nodeExec.Outputs = outputs
	return nil
}
