package nodes

import (
	constant2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	context2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/tools"
	"k8s.io/klog/v2"
)

type ToolNode struct {
	BaseNodeImpl
	tooBuilder *tools.ToolBuilder
}

func NewToolNode(ctx *context2.WorkflowContext, graphNode *difymodels.GraphNode) *ToolNode {
	toolNode := &ToolNode{
		BaseNodeImpl: BaseNodeImpl{
			nodeType:  constant2.Tool,
			ctx:       ctx,
			graphNode: graphNode,
		},
	}
	toolNode.NodeRunner = toolNode
	toolNode.tooBuilder = tools.NewToolBuilder()
	return toolNode
}

func (m *ToolNode) RunNode(nodeExec *context2.NodeExecution) error {
	tool := m.tooBuilder.BuildTool(m.ctx, m.graphNode.Data.ToolNodeData)
	toolResult, err := tool.RunTool()
	if err != nil {
		klog.ErrorS(err, "run tool error")
		return err
	}
	m.setOutputs(toolResult, nodeExec)
	return nil
}

func (m *ToolNode) setOutputs(toolResult any, nodeExec *context2.NodeExecution) {
	toolData := m.graphNode.Data.ToolNodeData
	nodeExec.Outputs = make(map[string]interface{})
	switch toolData.ProviderId {
	case constant2.Time.String():
		nodeExec.Outputs["text"] = toolResult
	}
}
