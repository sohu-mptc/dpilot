package nodes

import (
	backCtx "context"
	"encoding/json"

	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	context2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/logic/llmnode"
	"k8s.io/klog/v2"
)

const (
	NodeOutputLlmModel      = "__model__"
	NodeOutputLlmTokenUsage = "__token_usage__"
)

type LlmNode struct {
	BaseNodeImpl
}

func NewLlmNode(ctx *context2.WorkflowContext, graphNode *difymodels.GraphNode) *LlmNode {
	node := &LlmNode{
		BaseNodeImpl: BaseNodeImpl{
			nodeType:  constant.Llm,
			ctx:       ctx,
			graphNode: graphNode,
		},
	}
	node.NodeRunner = node
	return node
}

func (m *LlmNode) RunNode(nodeExec *context2.NodeExecution) error {
	runner := llmnode.NewLlmRunner(m.graphNode, m.ctx)
	klog.InfoS("LlmNode:RunNode", "AppId", m.ctx.Workflow.AppId, "RunId", m.ctx.RunId, "NodeId", m.graphNode.Id, "TaskId", m.ctx.TaskId)
	limiterManager := m.ctx.LlmLimiterManager
	llmTokenLimiter := limiterManager.GetLimiter(m.graphNode.Data.LlmData.Model.Name)
	if llmTokenLimiter != nil {
		err := llmTokenLimiter.Limiter.Wait(backCtx.Background())
		if err != nil {
			klog.InfoS("LlmNode:RunNode:Wait", "AppId", m.ctx.Workflow.AppId, "RunId", m.ctx.RunId, "NodeId", m.graphNode.Id, "TaskId", m.ctx.TaskId)
			return err
		}
	}
	result, tokenUsage, err := runner.RequestLlm()
	if err != nil {
		klog.ErrorS(err, "LLMRequestFailed", "AppId", m.ctx.Workflow.AppId,
			"RunId", m.ctx.RunId, "NodeId", m.graphNode.Id, "TaskId", m.ctx.TaskId)
		return err
	}
	nodeExec.Outputs = make(map[string]any)
	nodeExec.Outputs["text"] = result
	if m.graphNode.Data.LlmData.StructuredOutputEnabled && len(m.graphNode.Data.LlmData.StructuredOutput.Schema.Properties) > 0 {
		structuredOutput := make(map[string]interface{})
		err = json.Unmarshal([]byte(result), &structuredOutput)
		if err == nil {
			nodeExec.Outputs["structured_output"] = structuredOutput
		}
	}
	nodeExec.Outputs[NodeOutputLlmModel] = m.graphNode.Data.LlmData.Model.Name
	nodeExec.Outputs[NodeOutputLlmTokenUsage] = tokenUsage
	return nil
}
