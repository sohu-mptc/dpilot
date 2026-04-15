package llmnode

import (
	"fmt"

	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels/nodes"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/logic/llmnode/provider/openaiapicompatible"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/logic/llmnode/provider/openaiapicompatible/models"
)

type LlmProvider interface {
	DoRequest() (string, *models.Usage, error)
}

type LlmRunner struct {
	appId      string
	nodeConfig *nodes.GraphLlmNodeData
	ctx        *context.WorkflowContext
	LlmProvider
}

func NewLlmRunner(node *difymodels.GraphNode, ctx *context.WorkflowContext) *LlmRunner {
	return &LlmRunner{
		appId:      ctx.Workflow.AppId,
		nodeConfig: node.Data.LlmData,
		ctx:        ctx,
	}
}

func (m *LlmRunner) RequestLlm() (string, *models.Usage, error) {
	provider := m.getProvider(m.nodeConfig.Model.Provider)
	if provider == nil {
		err := fmt.Errorf("llm provider %s not found", m.nodeConfig.Model.Provider)
		return "", nil, err
	}
	m.LlmProvider = provider
	return m.DoRequest()
}

func (m *LlmRunner) getProvider(providerName string) LlmProvider {
	providerType := constant.FromProviderString(providerName)
	switch providerType {
	case constant.OpenaiApiCompatible:
		return openaiapicompatible.NewOpenaiApiCompatible(m.ctx, m.nodeConfig)
	case constant.Custom:
		return openaiapicompatible.NewOpenaiApiCompatible(m.ctx, m.nodeConfig)
	default:
		return nil
	}
}
