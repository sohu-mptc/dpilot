package llmnode

import (
	"errors"
	"testing"

	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels/nodes"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/logic/llmnode/provider/openaiapicompatible/models"
)

// fake provider implements LlmProvider for testing delegation
type fakeProvider struct {
	called bool
	resp   string
	usage  *models.Usage
	err    error
}

func (f *fakeProvider) DoRequest() (string, *models.Usage, error) {
	f.called = true
	return f.resp, f.usage, f.err
}

func makeCtx() *context.WorkflowContext {
	return &context.WorkflowContext{Workflow: &difymodels.Workflow{AppId: "app-test"}}
}

func TestGetProvider_Types(t *testing.T) {
	ctx := makeCtx()
	// openai provider string according to constant.FromProviderString
	runner := &LlmRunner{ctx: ctx, nodeConfig: &nodes.GraphLlmNodeData{Model: &nodes.GraphLlmNodeDataModel{Provider: "langgenius/openai_api_compatible/openai_api_compatible"}}}
	p := runner.getProvider(runner.nodeConfig.Model.Provider)
	if p == nil {
		t.Fatalf("expected provider for openai api compatible, got nil")
	}

	// custom provider should also return a provider (currently maps to OpenaiApiCompatible)
	runner.nodeConfig.Model.Provider = "custom"
	p = runner.getProvider(runner.nodeConfig.Model.Provider)
	if p == nil {
		t.Fatalf("expected provider for custom, got nil")
	}

	// unknown provider should return nil
	runner.nodeConfig.Model.Provider = "unknown-provider"
	p = runner.getProvider(runner.nodeConfig.Model.Provider)
	if p != nil {
		t.Fatalf("expected nil for unknown provider, got non-nil")
	}
}

func TestRequestLlm_ProviderNotFound(t *testing.T) {
	ctx := makeCtx()
	runner := &LlmRunner{ctx: ctx, nodeConfig: &nodes.GraphLlmNodeData{Model: &nodes.GraphLlmNodeDataModel{Provider: "does-not-exist"}}}
	_, _, err := runner.RequestLlm()
	if err == nil {
		t.Fatalf("expected error when provider not found")
	}
}

func TestDoRequest_DelegationToEmbeddedProvider(t *testing.T) {
	ctx := makeCtx()
	runner := &LlmRunner{ctx: ctx}
	fp := &fakeProvider{resp: "ok", usage: &models.Usage{TotalTokens: 42}, err: nil}
	// inject fake provider directly
	runner.LlmProvider = fp
	res, usage, err := runner.DoRequest()
	if err != nil {
		t.Fatalf("DoRequest returned unexpected error: %v", err)
	}
	if !fp.called {
		t.Fatalf("expected fake provider to be called")
	}
	if res != "ok" {
		t.Fatalf("unexpected response: %s", res)
	}
	if usage == nil || usage.TotalTokens != 42 {
		t.Fatalf("unexpected usage: %v", usage)
	}

	// also test error propagation
	fp2 := &fakeProvider{resp: "", usage: nil, err: errors.New("boom")}
	runner.LlmProvider = fp2
	_, _, err = runner.DoRequest()
	if err == nil {
		t.Fatalf("expected error to be propagated from provider")
	}
}
