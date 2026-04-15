package pgmodels

import (
	"encoding/json"
	"time"
)

// DifyConfig Dify platform configuration
type DifyConfig struct {
	ID           int       `json:"id"`
	PlatformURL  string    `json:"platform_url" binding:"required"`
	DBDatasource string    `json:"db_datasource" binding:"required"` // mysql or postgres
	DBHost       string    `json:"db_host" binding:"required"`
	DBPort       int       `json:"db_port" binding:"required"`
	DBUser       string    `json:"db_user" binding:"required"`
	DBPassword   string    `json:"db_password"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// N8NConfig N8N platform configuration
type N8NConfig struct {
	ID          int       `json:"id"`
	PlatformURL string    `json:"platform_url" binding:"required"`
	Enabled     bool      `json:"enabled"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// MarshalJSON Custom JSON serialization, hide Password (return empty string, frontend needs to re-enter)
func (c *DifyConfig) MarshalJSON() ([]byte, error) {
	type Alias DifyConfig
	return json.Marshal(&struct {
		DBPassword string `json:"db_password"`
		*Alias
	}{
		DBPassword: "",
		Alias:      (*Alias)(c),
	})
}