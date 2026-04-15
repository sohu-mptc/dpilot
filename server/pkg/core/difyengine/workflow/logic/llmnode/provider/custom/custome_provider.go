package custom

import (
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/logic/llmnode/provider/openaiapicompatible/models"
)

// CustomProvider implements the LlmProvider interface for custom LLM providers.
type CustomProvider struct {
}

func NewCustomProvider() *CustomProvider {
	return &CustomProvider{}
}

// DoRequest is a placeholder method for the custom provider.
func (m *CustomProvider) DoRequest() (string, *models.Usage, error) {
	return "", nil, nil
}
