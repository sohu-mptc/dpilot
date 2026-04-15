package nodes

import (
	"fmt"

	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	context2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/logic/httpnode"
)

type HttpRequestNode struct {
	BaseNodeImpl
}

func NewHttpRequestNode(ctx *context2.WorkflowContext, graphNode *difymodels.GraphNode) *HttpRequestNode {
	node := &HttpRequestNode{
		BaseNodeImpl{
			nodeType:  constant.HttpRequest,
			ctx:       ctx,
			graphNode: graphNode,
		},
	}
	node.NodeRunner = node
	return node
}

func (m *HttpRequestNode) RunNode(nodeExec *context2.NodeExecution) error {
	// use the injectable factory so tests can override behavior
	requestRunner := httpnode.NewHttpRequestRunnerFn(m.graphNode.Data.HttpRequestData, m.ctx)
	response, err := requestRunner.DoRequest()
	if err != nil {
		return err
	}
	outputs := nodeExec.Outputs
	if outputs == nil {
		outputs = make(map[string]any)
	}
	outputs["body"] = response.Body
	outputs["status_code"] = response.StatusCode
	outputs["headers"] = response.Headers
	outputs["files"] = response.Files
	nodeExec.Outputs = outputs
	return nil
}

func (m *HttpRequestNode) getRequestId() string {
	return fmt.Sprintf("%s_%s", m.ctx.Workflow.AppId, m.ctx.RunId)
}
