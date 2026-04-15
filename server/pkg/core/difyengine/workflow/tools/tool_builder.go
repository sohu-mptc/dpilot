package tools

import (
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels/nodes"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/base"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
)

type ToolBuilder struct{}

func NewToolBuilder() *ToolBuilder {
	return &ToolBuilder{}
}

func (m *ToolBuilder) BuildTool(ctx *context.WorkflowContext, toolData *nodes.GraphToolNodeData) base.BaseTool {
	switch toolData.ProviderId {
	case constant.Time.String():
		return NewTimeTool(toolData, ctx)
	}
	return nil
}
