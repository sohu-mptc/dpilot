package pgmodels

import (
	"database/sql"
	"encoding/json"
	"time"

	difymodels2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
)

type WorkflowEntity struct {
	Id                    string            `json:"id"`
	TenantId              string            `json:"tenant_id"`
	AppId                 string            `json:"app_id"`
	Type                  string            `json:"type"`
	Version               string            `json:"version"`
	Graph                 string            `json:"graph"`
	Features              string            `json:"features"`
	CreatedBy             sql.NullString    `json:"created_by"`
	CreatedAt             sql.NullTime      `json:"created_at"`
	UpdatedBy             sql.NullString    `json:"updated_by"`
	UpdatedAt             sql.NullTime      `json:"updated_at"`
	EnvironmentVariables  map[string]any    `json:"environment_variables"`
	ConversationVariables map[string]string `json:"conversation_variables"`
}

func (m *WorkflowEntity) ToWorkflow() *difymodels2.Workflow {
	graph := &difymodels2.GraphModel{}
	if m.Graph != "" {
		_ = json.Unmarshal([]byte(m.Graph), graph)
	}

	workflow := &difymodels2.Workflow{
		Id:                    m.Id,
		TenantId:              m.TenantId,
		AppId:                 m.AppId,
		Type:                  m.Type,
		Version:               m.Version,
		Graph:                 graph,
		Features:              m.Features,
		CreatedBy:             "",
		CreatedAt:             "",
		UpdatedBy:             "",
		UpdatedAt:             "",
		EnvironmentVariables:  m.EnvironmentVariables,
		ConversationVariables: m.ConversationVariables,
	}

	if m.CreatedBy.Valid {
		workflow.CreatedBy = m.CreatedBy.String
	}
	if m.CreatedAt.Valid {
		workflow.CreatedAt = m.CreatedAt.Time.Format(time.RFC3339)
	}
	if m.UpdatedBy.Valid {
		workflow.UpdatedBy = m.UpdatedBy.String
	}
	if m.UpdatedAt.Valid {
		workflow.UpdatedAt = m.UpdatedAt.Time.Format(time.RFC3339)
	}
	return workflow
}
