package difymodels

type ProviderModel struct {
	TenantId        string            `json:"tenant_id"`
	ProviderName    string            `json:"provider_name"`
	ModelName       string            `json:"model_name"`
	ModelType       string            `json:"model_type"`
	EncryptedConfig map[string]string `json:"encrypted_config"`
}
