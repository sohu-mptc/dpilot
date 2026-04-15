package nodes

import (
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	context2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
)

type IterationStartNode struct {
	BaseNodeImpl
}

func NewIterationStartNode(ctx *context2.WorkflowContext, graphNode *difymodels.GraphNode) *IterationStartNode {
	node := &IterationStartNode{
		BaseNodeImpl{
			nodeType:  constant.IterationStart,
			ctx:       ctx,
			graphNode: graphNode,
		},
	}
	node.NodeRunner = node
	return node
}

func (m *IterationStartNode) RunNode(nodeExec *context2.NodeExecution) error {
	// No logic, placeholder only
	nodeExec.Outputs = make(map[string]interface{})
	return nil
}
