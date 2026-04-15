package difymodels

type Workflow struct {
	Id                    string            `json:"id"`
	TenantId              string            `json:"tenant_id"`
	AppId                 string            `json:"app_id"`
	Type                  string            `json:"type"`
	Version               string            `json:"version"`
	Graph                 *GraphModel       `json:"graph"`
	Features              string            `json:"features"`
	CreatedBy             string            `json:"created_by"`
	CreatedAt             string            `json:"created_at"`
	UpdatedBy             string            `json:"updated_by"`
	UpdatedAt             string            `json:"updated_at"`
	EnvironmentVariables  map[string]any    `json:"environment_variables"`
	ConversationVariables map[string]string `json:"conversation_variables"`
}
