package nodes

type GraphLlmNodeDataModel struct {
	Provider         string         `json:"provider"`
	Name             string         `json:"name"`
	Mode             string         `json:"mode"`
	CompletionParams map[string]any `json:"completion_params"`
}

type GraphLlmNodeDataPromptTemplateItem struct {
	Role string `json:"role"`
	Text string `json:"text"`
	Id   string `json:"id"`
}

type GraphLlmNodeDataContext struct {
	Enabled          bool     `json:"enabled"`
	VariableSelector []string `json:"variable_selector"`
}

type GraphLlmNodeDataVisionConfigs struct {
	Detail           string   `json:"detail"`
	VariableSelector []string `json:"variable_selector"`
}

type GraphLlmNodeVision struct {
	Enabled bool                           `json:"enabled"`
	Configs *GraphLlmNodeDataVisionConfigs `json:"configs"`
}

type GraphLlmNodeSchema struct {
	Type                 string                         `json:"type"`
	Properties           map[string]*GraphLlmNodeSchema `json:"properties"`
	Required             []string                       `json:"required"`
	AdditionalProperties bool                           `json:"additionalProperties"`
	Items                *GraphLlmNodeSchema            `json:"items"`
}

type GraphLlmNodeDataStructuredOutput struct {
	Schema *GraphLlmNodeSchema `json:"schema"`
}

type GraphLlmNodeData struct {
	Model          *GraphLlmNodeDataModel                `json:"model"`
	PromptTemplate []*GraphLlmNodeDataPromptTemplateItem `json:"prompt_template"`
	Context        *GraphLlmNodeDataContext              `json:"context"`
	Vision         *GraphLlmNodeVision                   `json:"vision"`

	StructuredOutputEnabled bool                              `json:"structured_output_enabled"`
	StructuredOutput        *GraphLlmNodeDataStructuredOutput `json:"structured_output"`
}
