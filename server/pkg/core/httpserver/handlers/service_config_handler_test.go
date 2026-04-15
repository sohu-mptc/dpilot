package handlers

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sohu-mptc/dpilot/server/cmd/dpilot/app/configuration"
	coreerrors "github.com/sohu-mptc/dpilot/server/pkg/core/errors"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb/pgmodels"
	_ "modernc.org/sqlite"
)

func TestValidatePlatformURLReachable(t *testing.T) {
	t.Run("4xx 仍视为可达", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
		}))
		defer srv.Close()

		if err := validatePlatformURLReachable(srv.URL); err != nil {
			t.Fatalf("expected reachable, got error: %v", err)
		}
	})

	t.Run("5xx 视为不可达", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadGateway)
		}))
		defer srv.Close()

		if err := validatePlatformURLReachable(srv.URL); err == nil {
			t.Fatal("expected error for 5xx response")
		}
	})

	t.Run("非法 url 返回错误", func(t *testing.T) {
		if err := validatePlatformURLReachable("localhost:5678"); err == nil {
			t.Fatal("expected error for invalid url")
		}
	})
}

func TestBuildDifyDatabaseConnection(t *testing.T) {
	t.Run("mysql dsn", func(t *testing.T) {
		driver, dsn, err := buildDifyDatabaseConnection(&pgmodels.DifyConfig{
			DBDatasource: "mysql",
			DBHost:       "127.0.0.1",
			DBPort:       3306,
			DBUser:       "root",
			DBPassword:   "secret",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if driver != "mysql" {
			t.Fatalf("expected mysql driver, got %s", driver)
		}
		if dsn == "" {
			t.Fatal("expected mysql dsn")
		}
	})

	t.Run("postgres dsn", func(t *testing.T) {
		driver, dsn, err := buildDifyDatabaseConnection(&pgmodels.DifyConfig{
			DBDatasource: "postgres",
			DBHost:       "127.0.0.1",
			DBPort:       5432,
			DBUser:       "postgres",
			DBPassword:   "secret",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if driver != "postgres" {
			t.Fatalf("expected postgres driver, got %s", driver)
		}
		if dsn == "" {
			t.Fatal("expected postgres dsn")
		}
	})

	t.Run("非法数据源", func(t *testing.T) {
		if _, _, err := buildDifyDatabaseConnection(&pgmodels.DifyConfig{DBDatasource: "sqlite"}); err == nil {
			t.Fatal("expected error for unsupported datasource")
		}
	})
}

func TestServiceConfigHandler_SaveN8NConfig(t *testing.T) {
	handler := newTestServiceConfigHandler(t)
	restore := stubValidators(t, nil, nil)
	defer restore()

	recorder := performJSONRequest(t, handler.SaveN8NConfig, map[string]any{
		"platform_url": "https://n8n.example.com",
	})

	assertStatusCode(t, recorder, http.StatusOK)

	config, err := handler.dpilotDB.GetN8NConfig()
	if err != nil {
		t.Fatalf("expected saved config, got error: %v", err)
	}
	if config.PlatformURL != "https://n8n.example.com" {
		t.Fatalf("expected platform url to be saved, got %s", config.PlatformURL)
	}
}

func TestServiceConfigHandler_SaveN8NConfig_RejectsNonAdmin(t *testing.T) {
	handler := newTestServiceConfigHandler(t)
	restore := stubValidators(t, nil, nil)
	defer restore()

	recorder := performJSONRequestWithRole(t, handler.SaveN8NConfig, map[string]any{
		"platform_url": "https://n8n.example.com",
	}, pgmodels.RoleUser)

	assertStatusCode(t, recorder, http.StatusForbidden)
	assertErrorCode(t, recorder, "auth.admin_required")
}

func TestServiceConfigHandler_SaveN8NConfig_UnreachableURLDoesNotPersist(t *testing.T) {
	handler := newTestServiceConfigHandler(t)
	restore := stubValidators(t, errors.New("dial tcp timeout"), nil)
	defer restore()

	recorder := performJSONRequest(t, handler.SaveN8NConfig, map[string]any{
		"platform_url": "https://n8n.example.com",
	})

	assertStatusCode(t, recorder, http.StatusBadRequest)
	assertErrorCode(t, recorder, "config.platform_url_unreachable")

	_, err := handler.dpilotDB.GetN8NConfig()
	if !errors.Is(err, coreerrors.ErrN8NConfigNotFound) {
		t.Fatalf("expected config not to be saved, got err=%v", err)
	}
}

func TestServiceConfigHandler_SaveDifyConfig_DBFailureDoesNotPersist(t *testing.T) {
	handler := newTestServiceConfigHandler(t)
	restore := stubValidators(t, nil, func(config *pgmodels.DifyConfig) error {
		return errors.New("db ping failed")
	})
	defer restore()

	recorder := performJSONRequest(t, handler.SaveDifyConfig, map[string]any{
		"platform_url":  "https://dify.example.com",
		"db_datasource": "postgres",
		"db_host":       "127.0.0.1",
		"db_port":       5432,
		"db_user":       "postgres",
		"db_password":   "secret",
	})

	assertStatusCode(t, recorder, http.StatusBadRequest)
	assertErrorCode(t, recorder, "config.dify_db_connection_failed")

	_, err := handler.dpilotDB.GetDifyConfig()
	if !errors.Is(err, coreerrors.ErrDifyConfigNotFound) {
		t.Fatalf("expected config not to be saved, got err=%v", err)
	}
}

func TestServiceConfigHandler_SaveDifyConfig_MaskedPasswordRestoresExistingValue(t *testing.T) {
	handler := newTestServiceConfigHandler(t)
	restore := stubValidators(t, nil, nil)
	defer restore()

	err := handler.dpilotDB.SaveDifyConfig(&pgmodels.DifyConfig{
		PlatformURL:  "https://old.example.com",
		DBDatasource: "postgres",
		DBHost:       "127.0.0.1",
		DBPort:       5432,
		DBUser:       "postgres",
		DBPassword:   "old-secret",
	})
	if err != nil {
		t.Fatalf("seed config failed: %v", err)
	}

	recorder := performJSONRequest(t, handler.SaveDifyConfig, map[string]any{
		"platform_url":  "https://new.example.com",
		"db_datasource": "postgres",
		"db_host":       "127.0.0.1",
		"db_port":       5432,
		"db_user":       "postgres",
		"db_password":   maskedPasswordPlaceholder,
	})

	assertStatusCode(t, recorder, http.StatusOK)

	config, err := handler.dpilotDB.GetDifyConfig()
	if err != nil {
		t.Fatalf("expected saved config, got error: %v", err)
	}
	if config.PlatformURL != "https://new.example.com" {
		t.Fatalf("expected platform url to be updated, got %s", config.PlatformURL)
	}
	if config.DBPassword != "old-secret" {
		t.Fatalf("expected old password to be preserved, got %s", config.DBPassword)
	}
}

func TestServiceConfigHandler_TestDifyConnection_UsesStoredPassword(t *testing.T) {
	handler := newTestServiceConfigHandler(t)
	capturedPassword := ""
	restore := stubValidators(t, nil, func(config *pgmodels.DifyConfig) error {
		capturedPassword = config.DBPassword
		return nil
	})
	defer restore()

	err := handler.dpilotDB.SaveDifyConfig(&pgmodels.DifyConfig{
		PlatformURL:  "https://existing.example.com",
		DBDatasource: "postgres",
		DBHost:       "127.0.0.1",
		DBPort:       5432,
		DBUser:       "postgres",
		DBPassword:   "stored-secret",
	})
	if err != nil {
		t.Fatalf("seed config failed: %v", err)
	}

	recorder := performJSONRequest(t, handler.TestDifyConnection, map[string]any{
		"platform_url":  "https://existing.example.com",
		"db_datasource": "postgres",
		"db_host":       "127.0.0.1",
		"db_port":       5432,
		"db_user":       "postgres",
		"db_password":   "",
	})

	assertStatusCode(t, recorder, http.StatusOK)
	if capturedPassword != "stored-secret" {
		t.Fatalf("expected stored password to be used, got %s", capturedPassword)
	}
}

func TestServiceConfigHandler_TestN8NConnection_EmptyURL(t *testing.T) {
	handler := newTestServiceConfigHandler(t)
	restore := stubValidators(t, nil, nil)
	defer restore()

	recorder := performJSONRequest(t, handler.TestN8NConnection, map[string]any{
		"platform_url": "",
	})

	assertStatusCode(t, recorder, http.StatusBadRequest)
	assertErrorCode(t, recorder, "common.invalid_request")
}

func newTestServiceConfigHandler(t *testing.T) *ServiceConfigHandler {
	t.Helper()

	gin.SetMode(gin.TestMode)

	originalWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd failed: %v", err)
	}

	tempDir := t.TempDir()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("chdir temp dir failed: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(originalWD)
	})

	dbPath := filepath.Join(tempDir, "dpilot.db")
	if err := initSQLiteDB(dbPath); err != nil {
		t.Fatalf("init sqlite db failed: %v", err)
	}

	config := &configuration.EnvConfig{}
	config.DpilotDB.Type = dpilotdb.DBTypeSQLite
	config.DpilotDB.ConnectTimeout = 5

	return NewServiceConfigHandler(dpilotdb.NewDPilotDB(config), config)
}

func initSQLiteDB(dbPath string) error {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	sqlBytes, err := os.ReadFile(testSQLiteInitSQLPath())
	if err != nil {
		return err
	}

	cleanSQL := stripSQLComments(string(sqlBytes))
	statements := strings.Split(cleanSQL, ";")
	for _, statement := range statements {
		statement = strings.TrimSpace(statement)
		if statement == "" || strings.HasPrefix(statement, "--") {
			continue
		}
		if _, err := db.Exec(statement); err != nil {
			return err
		}
	}
	return nil
}

func stripSQLComments(sqlContent string) string {
	lines := strings.Split(sqlContent, "\n")
	filtered := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "--") {
			continue
		}
		filtered = append(filtered, line)
	}
	return strings.Join(filtered, "\n")
}

func testSQLiteInitSQLPath() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Join(filepath.Dir(file), "../../../../conf/init.sqlite.sql"))
}

func stubValidators(t *testing.T, platformErr error, difyDBFunc func(*pgmodels.DifyConfig) error) func() {
	t.Helper()

	originalPlatform := validatePlatformURLReachableFunc
	originalDifyDB := validateDifyDatabaseReachableFunc

	validatePlatformURLReachableFunc = func(rawURL string) error {
		return platformErr
	}
	if difyDBFunc != nil {
		validateDifyDatabaseReachableFunc = difyDBFunc
	} else {
		validateDifyDatabaseReachableFunc = func(config *pgmodels.DifyConfig) error {
			return nil
		}
	}

	return func() {
		validatePlatformURLReachableFunc = originalPlatform
		validateDifyDatabaseReachableFunc = originalDifyDB
	}
}

func performJSONRequest(t *testing.T, handlerFunc gin.HandlerFunc, payload map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	return performJSONRequestWithRole(t, handlerFunc, payload, pgmodels.RoleSysAdmin)
}

func performJSONRequestWithRole(t *testing.T, handlerFunc gin.HandlerFunc, payload map[string]any, role string) *httptest.ResponseRecorder {
	t.Helper()

	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload failed: %v", err)
	}

	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	request := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept-Language", "zh-CN")
	context.Request = request
	context.Set("role", role)

	handlerFunc(context)
	return recorder
}

func assertStatusCode(t *testing.T, recorder *httptest.ResponseRecorder, want int) {
	t.Helper()
	if recorder.Code != want {
		t.Fatalf("expected status %d, got %d, body=%s", want, recorder.Code, recorder.Body.String())
	}
}

func assertErrorCode(t *testing.T, recorder *httptest.ResponseRecorder, want string) {
	t.Helper()

	var payload struct {
		ErrorCode string `json:"error_code"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("unmarshal response failed: %v", err)
	}
	if payload.ErrorCode != want {
		t.Fatalf("expected error_code %s, got %s, body=%s", want, payload.ErrorCode, recorder.Body.String())
	}
}