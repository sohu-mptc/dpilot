package nodes

import (
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/base"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
)

type NodeBuilderImpl struct {
}

func NewNodeBuilderImpl() *NodeBuilderImpl {
	return &NodeBuilderImpl{}
}

func (m *NodeBuilderImpl) BuildNode(ctx *context.WorkflowContext, graphNode *difymodels.GraphNode) base.BaseNode {
	switch graphNode.Data.Type {
	case constant.Start.String():
		return NewStartNode(ctx, graphNode)
	case constant.End.String():
		return NewEndNode(ctx, graphNode)
	case constant.Code.String():
		return NewCodeNode(ctx, graphNode)
	case constant.Llm.String():
		return NewLlmNode(ctx, graphNode)
	case constant.HttpRequest.String():
		return NewHttpRequestNode(ctx, graphNode)
	case constant.IfElse.String():
		return NewIfElseNode(ctx, graphNode)
	case constant.VariableAggregator.String():
		return NewVariableAggregatorNode(ctx, graphNode)
	case constant.Iteration.String():
		return NewIterationNode(ctx, graphNode)
	case constant.IterationStart.String():
		return NewIterationStartNode(ctx, graphNode)
	case constant.Tool.String():
		return NewToolNode(ctx, graphNode)
	case constant.ListOperator.String():
		return NewListOperatorNode(ctx, graphNode)
	default:
		return nil
	}
}
