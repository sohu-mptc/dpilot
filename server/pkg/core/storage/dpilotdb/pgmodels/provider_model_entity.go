package pgmodels

import (
	"encoding/json"

	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
)

type ProviderModelEntity struct {
	Id           string `json:"id"`
	TenantId     string `json:"tenant_id"`
	ProviderName string `json:"provider_name"`
	ModelName    string `json:"model_name"`
	ModelType    string `json:"model_type"`
	CredentialId string `json:"credential_id"`
	IsValid      bool   `json:"is_valid"`
}

func (m *ProviderModelEntity) ToProviderModel(encryptedConfig string) *difymodels.ProviderModel {
	provider := &difymodels.ProviderModel{
		TenantId:        m.TenantId,
		ProviderName:    m.ProviderName,
		ModelName:       m.ModelName,
		ModelType:       m.ModelType,
		EncryptedConfig: make(map[string]string),
	}
	if encryptedConfig != "" {
		config := make(map[string]string)
		if err := json.Unmarshal([]byte(encryptedConfig), &config); err == nil {
			provider.EncryptedConfig = config
		}
	}
	return provider
}
