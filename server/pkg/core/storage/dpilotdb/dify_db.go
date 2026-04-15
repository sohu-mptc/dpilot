package dpilotdb

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb/pgmodels"
	"k8s.io/klog/v2"
)

type DifyDB struct {
	__connStr string
	dbConn    *DBConnection
	dpilotDB  *DPilotDB
	mu        sync.RWMutex
}

var (
	difyInstance *DifyDB
	difyOnce     sync.Once
)

func GetDifyInstance(dpilotDB *DPilotDB) *DifyDB {
	difyOnce.Do(func() {
		difyInstance = &DifyDB{
			dpilotDB: dpilotDB,
			dbConn:   &DBConnection{driver: "postgres"},
		}
		// Initialize connection string
		difyInstance.refreshConnStr()
	})

	// Verify connection on each instance retrieval, refresh if unavailable
	if difyInstance.__connStr != "" && !difyInstance.ping() {
		klog.Warning("Dify database connection ping failed, refreshing connection...")
		difyInstance.refreshConnection()
	}

	return difyInstance
}

// refreshConnStr fetches Dify config from DPilotDB and refreshes the connection string
func (m *DifyDB) refreshConnStr() {
	config, err := m.dpilotDB.GetDifyConfig()
	if err != nil {
		klog.ErrorS(err, "Failed to get Dify config")
		return
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	// Build connection string from config
	if config.DBDatasource == "mysql" {
		m.__connStr = fmt.Sprintf(
			"%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			config.DBUser, config.DBPassword, config.DBHost, config.DBPort, "dify")
	} else {
		// postgres
		sslMode := "disable"
		m.__connStr = fmt.Sprintf(
			"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s connect_timeout=10 timezone=Asia/Shanghai",
			config.DBHost, config.DBPort, config.DBUser, config.DBPassword, "dify", sslMode)
	}
}

// getConnStr returns the current connection string (thread-safe)
func (m *DifyDB) getConnStr() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.__connStr
}

// ping verifies if the database connection is available
func (m *DifyDB) ping() bool {
	connStr := m.getConnStr()
	if connStr == "" {
		return false
	}

	db, err := sql.Open(m.dbConn.driver, connStr)
	if err != nil {
		klog.ErrorS(err, "Failed to open database connection for ping")
		return false
	}
	defer db.Close()

	// Set a short timeout for ping test
	db.SetMaxOpenConns(1)
	db.SetConnMaxLifetime(0)

	if err := db.Ping(); err != nil {
		klog.ErrorS(err, "Database ping failed")
		return false
	}
	return true
}

// refreshConnection refreshes the connection string and verifies the connection
func (m *DifyDB) refreshConnection() {
	// Re-read config from database and update connection string
	m.refreshConnStr()
	klog.InfoS("Refreshed dify database connection string")
}

func (m *DifyDB) IsAppIdExists(appId string) bool {
	sqlStr := "SELECT id FROM apps WHERE id = $1 LIMIT 1"
	row, err := m.dbConn.QueryRow(m.getConnStr(), sqlStr, appId)
	if err != nil {
		return false
	}
	var id string
	if err := row.Scan(&id); err != nil {
		return false
	}
	return true
}

func (m *DifyDB) QueryAppApiKey(appId string) []string {
	apiKeys := make([]string, 0)
	sqlStr := "select token from api_tokens where app_id=$1"

	rows, err := m.dbConn.QueryRows(m.getConnStr(), sqlStr, appId)
	if err != nil {
		return nil
	}
	defer rows.Close()

	for rows.Next() {
		var token string
		err = rows.Scan(&token)
		if err != nil {
			continue
		}
		apiKeys = append(apiKeys, token)
	}
	return apiKeys
}

func (m *DifyDB) QueryProviderModels(tenantId string) ([]*pgmodels.ProviderModelEntity, error) {
	sqlStr := `SELECT id, tenant_id, model_name, model_type, credential_id, is_valid from provider_models where tenant_id = $1`
	rows, err := m.dbConn.QueryRows(m.getConnStr(), sqlStr, tenantId)
	if err != nil {
		klog.Errorf("Failed to query provider models: %v", err)
		return nil, err
	}
	defer rows.Close()

	var modelsList []*pgmodels.ProviderModelEntity
	for rows.Next() {
		var model pgmodels.ProviderModelEntity
		if err := rows.Scan(&model.Id, &model.TenantId, &model.ModelName, &model.ModelType, &model.CredentialId, &model.IsValid); err != nil {
			klog.Errorf("Failed to scan row: %v", err)
			continue
		}
		modelsList = append(modelsList, &model)
	}
	return modelsList, nil
}

func (m *DifyDB) QueryEncryptedConfigByIds(credentialIds []string) (map[string]string, error) {
	sqlTmp := "select id, encrypted_config from provider_model_credentials where id in (%s)"
	sqlStr := fmt.Sprintf(sqlTmp, "'"+strings.Join(credentialIds, "','")+"'")

	rows, err := m.dbConn.QueryRows(m.getConnStr(), sqlStr)
	if err != nil {
		klog.Errorf("Failed to query encrypted config: %v", err)
		return nil, err
	}
	defer rows.Close()

	encryptedConfigMap := make(map[string]string)
	for rows.Next() {
		var id, encryptedConfig string
		if err := rows.Scan(&id, &encryptedConfig); err != nil {
			klog.Errorf("Failed to scan row: %v", err)
			continue
		}
		encryptedConfigMap[id] = encryptedConfig
	}
	return encryptedConfigMap, nil
}

func (m *DifyDB) QueryWorkflowByAppId(appId string) (*pgmodels.WorkflowEntity, error) {
	sqlStr := `
		SELECT
			id,
			tenant_id,
			app_id,
			type,
			version,
			graph,
			features,
			created_by,
			created_at,
			updated_by,
			updated_at,
			environment_variables,
			conversation_variables
		FROM
			workflows
		WHERE
			app_id = $1
		ORDER BY created_at DESC
		LIMIT 1
	`
	return m.doQueryWorkflow(sqlStr, appId)
}

func (m *DifyDB) doQueryWorkflow(sqlStr string, args ...interface{}) (*pgmodels.WorkflowEntity, error) {
	row, err := m.dbConn.QueryRow(m.getConnStr(), sqlStr, args...)
	if err != nil {
		klog.Errorf("Failed to query workflow: %v", err)
		return nil, err
	}
	var workflow pgmodels.WorkflowEntity
	var envVars, convVars string
	if err = row.Scan(&workflow.Id, &workflow.TenantId, &workflow.AppId, &workflow.Type, &workflow.Version, &workflow.Graph,
		&workflow.Features, &workflow.CreatedBy, &workflow.CreatedAt, &workflow.UpdatedBy,
		&workflow.UpdatedAt, &envVars, &convVars); err != nil {
		klog.Errorf("Failed to scan row: %v", err)
		klog.InfoS("QueryWorkflow", "SQL", sqlStr, "ARGS", args, "Conn", m.getConnStr())
		return nil, err
	}

	// Parse JSON string to map
	if envVars != "" {
		if err = json.Unmarshal([]byte(envVars), &workflow.EnvironmentVariables); err != nil {
			klog.Errorf("Failed to unmarshal environment_variables: %v", err)
		}
	}
	if convVars != "" {
		if err = json.Unmarshal([]byte(convVars), &workflow.ConversationVariables); err != nil {
			klog.Errorf("Failed to unmarshal conversation_variables: %v", err)
		}
	}
	return &workflow, nil
}