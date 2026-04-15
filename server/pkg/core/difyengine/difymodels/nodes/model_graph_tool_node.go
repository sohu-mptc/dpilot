package nodes

type GraphToolNodeData struct {
	Type         string `json:"type"`
	ProviderId   string `json:"provider_id"`
	ProviderType string `json:"provider_type"`
	ProviderName string `json:"provider_name"`
	ToolName     string `json:"tool_name"`
	ToolLabel    string `json:"tool_label"`

	ToolParameters     map[string]*GraphToolParamItem `json:"tool_parameters"`
	ToolConfigurations map[string]*GraphToolParamItem `json:"tool_configurations"`
}

type GraphToolParamItem struct {
	Type  string      `json:"type"`
	Value interface{} `json:"value"`
}
