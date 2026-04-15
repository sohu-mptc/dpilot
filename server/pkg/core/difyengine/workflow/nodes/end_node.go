package nodes

import (
	"fmt"

	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
	difymodels2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	context2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
)

type EndNode struct {
	BaseNodeImpl
}

func NewEndNode(ctx *context2.WorkflowContext, graphNode *difymodels2.GraphNode) *EndNode {
	node := &EndNode{
		BaseNodeImpl{
			nodeType:  constant.End,
			ctx:       ctx,
			graphNode: graphNode,
		},
	}
	node.NodeRunner = node
	return node
}

func (m *EndNode) RunNode(nodeExec *context2.NodeExecution) error {
	outputs := make(map[string]any)
	if len(m.graphNode.Data.EndData.Outputs) == 0 {
		return nil
	}
	for _, output := range m.graphNode.Data.EndData.Outputs {
		if len(output.ValueSelector) < 2 {
			nodeRunErr := difymodels2.NewNodeRunError("invalid value_selector format", -1, false)
			nodeExec.SetFailed(nodeRunErr.(*difymodels2.NodeRunError))
			return nodeRunErr
		}
		var ok = false
		value, err := m.ctx.GetNodeOutputValueByAny(output.ValueSelector)
		if err == nil {
			outputs[output.Variable] = value
			ok = true
		}
		if !ok {
			nodeRunErr := difymodels2.NewNodeRunError(
				fmt.Sprintf("variable %s not found", output.Variable), -1, false)
			nodeExec.SetFailed(nodeRunErr.(*difymodels2.NodeRunError))
			return nodeRunErr
		}
	}
	outputs["app_id"] = m.ctx.Workflow.AppId // default output
	outputs["workflow_run_id"] = m.ctx.RunId // default output
	nodeExec.Outputs = outputs
	return nil
}
