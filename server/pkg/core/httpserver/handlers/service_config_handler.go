package handlers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sohu-mptc/dpilot/server/cmd/dpilot/app/configuration"
	coreerrors "github.com/sohu-mptc/dpilot/server/pkg/core/errors"
	"github.com/sohu-mptc/dpilot/server/pkg/core/httpserver/response"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb/pgmodels"
)

type ServiceConfigHandler struct {
	dpilotDB  *dpilotdb.DPilotDB
	envConfig *configuration.EnvConfig
}

const maskedPasswordPlaceholder = "******"

var (
	validatePlatformURLReachableFunc  = validatePlatformURLReachable
	validateDifyDatabaseReachableFunc = validateDifyDatabaseReachable
)

// DPilotDBConfig DPilot database configuration structure for API response
type DPilotDBConfig struct {
	Type           string `json:"type"`
	Host           string `json:"host"`
	Port           int    `json:"port"`
	User           string `json:"user"`
	Password       string `json:"password"`
	ConnectTimeout int    `json:"connect_timeout"`
	SslMode        string `json:"ssl_mode"`
}

func NewServiceConfigHandler(dpilotDB *dpilotdb.DPilotDB, envConfig *configuration.EnvConfig) *ServiceConfigHandler {
	return &ServiceConfigHandler{
		dpilotDB:  dpilotDB,
		envConfig: envConfig,
	}
}

func (m *ServiceConfigHandler) requireSysAdmin(c *gin.Context) bool {
	roleValue, _ := c.Get("role")
	role, _ := roleValue.(string)
	if role != pgmodels.RoleSysAdmin {
		response.RespondError(c, http.StatusForbidden, "auth.admin_required", nil)
		return false
	}
	return true
}

// GetDPilotDBConfig Get DPilot database configuration
func (m *ServiceConfigHandler) GetDPilotDBConfig(c *gin.Context) {
	if m.envConfig == nil {
		response.RespondError(c, http.StatusInternalServerError, "config.not_initialized", nil)
		return
	}

	config := DPilotDBConfig{
		Type:           m.envConfig.DpilotDB.Type,
		Host:           m.envConfig.DpilotDB.Host,
		Port:           m.envConfig.DpilotDB.Port,
		User:           m.envConfig.DpilotDB.User,
		Password:       maskedPasswordPlaceholder,
		ConnectTimeout: m.envConfig.DpilotDB.ConnectTimeout,
		SslMode:        m.envConfig.DpilotDB.SslMode,
	}

	c.JSON(http.StatusOK, gin.H{"data": config})
}

// GetDifyConfig Get Dify configuration
func (m *ServiceConfigHandler) GetDifyConfig(c *gin.Context) {
	config, err := m.dpilotDB.GetDifyConfig()
	if err != nil {
		if errors.Is(err, coreerrors.ErrDifyConfigNotFound) {
			c.JSON(http.StatusOK, gin.H{"data": nil})
			return
		}
		response.RespondError(c, http.StatusInternalServerError, "config.fetch_failed", nil)
		return
	}

	// Password masking - hide real password when sending to frontend
	if config.DBPassword != "" {
		config.DBPassword = maskedPasswordPlaceholder
	}

	c.JSON(http.StatusOK, gin.H{"data": config})
}

// SaveDifyConfig Save Dify configuration
func (m *ServiceConfigHandler) SaveDifyConfig(c *gin.Context) {
	if !m.requireSysAdmin(c) {
		return
	}

	var config pgmodels.DifyConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		response.RespondError(c, http.StatusBadRequest, "common.invalid_request", nil)
		return
	}

	// Validate datasource type
	if config.DBDatasource != "mysql" && config.DBDatasource != "postgres" {
		response.RespondError(c, http.StatusBadRequest, "config.datasource_invalid", nil)
		return
	}

	// Validate required fields (allow empty Password or ******, SaveDifyConfig will keep original password from database)
	if config.PlatformURL == "" || config.DBHost == "" || config.DBUser == "" {
		response.RespondError(c, http.StatusBadRequest, "config.required_fields_missing", nil)
		return
	}

	if config.DBPort <= 0 {
		response.RespondError(c, http.StatusBadRequest, "config.port_invalid", nil)
		return
	}

	if err := m.restoreDifyPassword(&config); err != nil {
		response.RespondError(c, http.StatusBadRequest, "config.test_requires_saved", nil)
		return
	}

	if err := validatePlatformURLReachableFunc(config.PlatformURL); err != nil {
		response.RespondError(c, http.StatusBadRequest, "config.platform_url_unreachable", map[string]interface{}{"reason": err.Error()})
		return
	}

	if err := validateDifyDatabaseReachableFunc(&config); err != nil {
		response.RespondError(c, http.StatusBadRequest, "config.dify_db_connection_failed", map[string]interface{}{"reason": err.Error()})
		return
	}

	if err := m.dpilotDB.SaveDifyConfig(&config); err != nil {
		response.RespondError(c, http.StatusInternalServerError, "config.save_failed", nil)
		return
	}

	response.RespondMessage(c, http.StatusOK, "config.dify.save.success", nil, nil)
}

// GetN8NConfig Get N8N configuration
func (m *ServiceConfigHandler) GetN8NConfig(c *gin.Context) {
	config, err := m.dpilotDB.GetN8NConfig()
	if err != nil {
		if errors.Is(err, coreerrors.ErrN8NConfigNotFound) {
			c.JSON(http.StatusOK, gin.H{"data": nil})
			return
		}
		response.RespondError(c, http.StatusInternalServerError, "config.fetch_failed", nil)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": config})
}

// SaveN8NConfig Save N8N configuration
func (m *ServiceConfigHandler) SaveN8NConfig(c *gin.Context) {
	if !m.requireSysAdmin(c) {
		return
	}

	var config pgmodels.N8NConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		response.RespondError(c, http.StatusBadRequest, "common.invalid_request", nil)
		return
	}

	if config.PlatformURL == "" {
		response.RespondError(c, http.StatusBadRequest, "config.platform_url_required", nil)
		return
	}

	if err := validatePlatformURLReachableFunc(config.PlatformURL); err != nil {
		response.RespondError(c, http.StatusBadRequest, "config.platform_url_unreachable", map[string]interface{}{"reason": err.Error()})
		return
	}

	if err := m.dpilotDB.SaveN8NConfig(&config); err != nil {
		response.RespondError(c, http.StatusInternalServerError, "config.save_failed", nil)
		return
	}

	response.RespondMessage(c, http.StatusOK, "config.n8n.save.success", nil, nil)
}

// TestDifyConnection Test Dify platform and database connection
func (m *ServiceConfigHandler) TestDifyConnection(c *gin.Context) {
	if !m.requireSysAdmin(c) {
		return
	}

	var config pgmodels.DifyConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		response.RespondError(c, http.StatusBadRequest, "common.invalid_request", nil)
		return
	}

	if err := m.restoreDifyPassword(&config); err != nil {
		response.RespondError(c, http.StatusBadRequest, "config.test_requires_saved", nil)
		return
	}

	if err := validatePlatformURLReachableFunc(config.PlatformURL); err != nil {
		response.RespondError(c, http.StatusBadRequest, "config.platform_url_unreachable", map[string]interface{}{"reason": err.Error()})
		return
	}

	if err := validateDifyDatabaseReachableFunc(&config); err != nil {
		response.RespondError(c, http.StatusBadRequest, "config.dify_db_connection_failed", map[string]interface{}{"reason": err.Error()})
		return
	}

	response.RespondMessage(c, http.StatusOK, "config.connection_test_success", nil, nil)
}

// TestN8NConnection Test N8N platform connection
func (m *ServiceConfigHandler) TestN8NConnection(c *gin.Context) {
	if !m.requireSysAdmin(c) {
		return
	}

	var config pgmodels.N8NConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		response.RespondError(c, http.StatusBadRequest, "common.invalid_request", nil)
		return
	}

	if config.PlatformURL == "" {
		response.RespondError(c, http.StatusBadRequest, "config.platform_url_required", nil)
		return
	}

	if err := validatePlatformURLReachableFunc(config.PlatformURL); err != nil {
		response.RespondError(c, http.StatusBadRequest, "config.platform_url_unreachable", map[string]interface{}{"reason": err.Error()})
		return
	}

	response.RespondMessage(c, http.StatusOK, "config.connection_test_success", nil, nil)
}

func (m *ServiceConfigHandler) restoreDifyPassword(config *pgmodels.DifyConfig) error {
	if config.DBPassword != "" && config.DBPassword != maskedPasswordPlaceholder {
		return nil
	}

	existing, err := m.dpilotDB.GetDifyConfig()
	if err != nil {
		return err
	}

	config.DBPassword = existing.DBPassword
	return nil
}

func validatePlatformURLReachable(rawURL string) error {
	parsedURL, err := url.ParseRequestURI(strings.TrimSpace(rawURL))
	if err != nil {
		return fmt.Errorf("invalid url: %w", err)
	}
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return fmt.Errorf("unsupported scheme %q", parsedURL.Scheme)
	}

	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, parsedURL.String(), nil)
	if err != nil {
		return err
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusInternalServerError {
		return fmt.Errorf("unexpected status code %d", resp.StatusCode)
	}
	return nil
}

func validateDifyDatabaseReachable(config *pgmodels.DifyConfig) error {
	driver, dsn, err := buildDifyDatabaseConnection(config)
	if err != nil {
		return err
	}

	db, err := sql.Open(driver, dsn)
	if err != nil {
		return err
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db.SetMaxOpenConns(1)
	db.SetConnMaxLifetime(0)

	return db.PingContext(ctx)
}

func buildDifyDatabaseConnection(config *pgmodels.DifyConfig) (string, string, error) {
	switch config.DBDatasource {
	case "mysql":
		return "mysql", fmt.Sprintf(
			"%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			config.DBUser, config.DBPassword, config.DBHost, config.DBPort, "dify",
		), nil
	case "postgres":
		return "postgres", fmt.Sprintf(
			"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable connect_timeout=5 timezone=Asia/Shanghai",
			config.DBHost, config.DBPort, config.DBUser, config.DBPassword, "dify",
		), nil
	default:
		return "", "", fmt.Errorf("unsupported datasource %q", config.DBDatasource)
	}
}