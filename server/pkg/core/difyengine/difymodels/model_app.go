package difymodels

import (
	"database/sql"
	"time"

	_ "github.com/lib/pq"
)

type App struct {
	Id               string `json:"id"`
	Name             string `json:"name"`
	Description      string `json:"description"`
	Mode             string `json:"mode"`
	AppModelConfigId string `json:"app_model_config_id"`
	WorkflowId       string `json:"workflow_id"`
	Status           string `json:"status"`
	CreatedBy        string `json:"created_by"`
	CreatedAt        string `json:"created_at"`
	UpdatedBy        string `json:"updated_by"`
	UpdatedAt        string `json:"updated_at"`
}

type AppRaw struct {
	Id               string         `json:"id"`
	Name             string         `json:"name"`
	Description      string         `json:"description"`
	Mode             string         `json:"mode"`
	AppModelConfigId sql.NullString `json:"app_model_config_id"`
	WorkflowId       string         `json:"workflow_id"`
	Status           string         `json:"status"`
	CreatedBy        sql.NullString `json:"created_by"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedBy        sql.NullString `json:"updated_by"`
	UpdatedAt        time.Time      `json:"updated_at"`
}

func (m *AppRaw) ToApp() *App {
	app := &App{
		Id:               m.Id,
		Name:             m.Name,
		Description:      m.Description,
		Mode:             m.Mode,
		AppModelConfigId: m.AppModelConfigId.String,
		WorkflowId:       m.WorkflowId,
		Status:           m.Status,
		CreatedBy:        m.CreatedBy.String,
		CreatedAt:        m.CreatedAt.In(__loc).Format(time.DateTime),
		UpdatedBy:        m.UpdatedBy.String,
		UpdatedAt:        m.UpdatedAt.In(__loc).Format(time.DateTime),
	}
	return app
}
