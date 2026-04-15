package context

import (
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/base"
)

// NodeBuilder is an interface that defines a method for building nodes in a workflow context.
type NodeBuilder interface {
	BuildNode(ctx *WorkflowContext, graphNode *difymodels.GraphNode) base.BaseNode
}
