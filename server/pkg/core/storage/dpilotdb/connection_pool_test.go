package dpilotdb

import (
	"strings"
	"sync"
	"testing"

	"github.com/sohu-mptc/dpilot/server/cmd/dpilot/app/configuration"
)

func TestNewDBConnection(t *testing.T) {
	tests := []struct {
		name         string
		dbType       string
		expectedType string
	}{
		{
			name:         "postgres connection",
			dbType:       DBTypePostgres,
			expectedType: DBTypePostgres,
		},
		{
			name:         "mysql connection",
			dbType:       DBTypeMySQL,
			expectedType: DBTypeMySQL,
		},
		{
			name:         "sqlite connection",
			dbType:       DBTypeSQLite,
			expectedType: DBTypeSQLite,
		},
		{
			name:         "empty defaults to sqlite",
			dbType:       "",
			expectedType: DBTypeSQLite,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &configuration.EnvConfig{}
			config.DpilotDB.Type = tt.dbType
			conn := NewDBConnection(config)
			if conn == nil {
				t.Error("NewDBConnection returned nil")
				return
			}
			if conn.GetDBType() != tt.expectedType {
				t.Errorf("GetDBType() = %q, want %q", conn.GetDBType(), tt.expectedType)
			}
		})
	}
}

func TestDBConnection_GetDPilotConn(t *testing.T) {
	tests := []struct {
		name    string
		dbType  string
		setup   func(cfg *configuration.EnvConfig)
		checkFn func(t *testing.T, connStr string)
	}{
		{
			name:   "postgres connection string",
			dbType: DBTypePostgres,
			setup: func(cfg *configuration.EnvConfig) {
				cfg.DpilotDB.Type = DBTypePostgres
				cfg.DpilotDB.Host = "localhost"
				cfg.DpilotDB.Port = 5432
				cfg.DpilotDB.User = "testuser"
				cfg.DpilotDB.Password = "testpass"
				cfg.DpilotDB.SslMode = "disable"
				cfg.DpilotDB.ConnectTimeout = 10
			},
			checkFn: func(t *testing.T, connStr string) {
				if !strings.Contains(connStr, "host=localhost") {
					t.Error("connection string should contain host=localhost")
				}
				if !strings.Contains(connStr, "port=5432") {
					t.Error("connection string should contain port=5432")
				}
				if !strings.Contains(connStr, "user=testuser") {
					t.Error("connection string should contain user=testuser")
				}
				if !strings.Contains(connStr, "password=testpass") {
					t.Error("connection string should contain password=testpass")
				}
				if !strings.Contains(connStr, "dbname=dpilot") {
					t.Error("connection string should contain dbname=dpilot")
				}
			},
		},
		{
			name:   "mysql connection string",
			dbType: DBTypeMySQL,
			setup: func(cfg *configuration.EnvConfig) {
				cfg.DpilotDB.Type = DBTypeMySQL
				cfg.DpilotDB.Host = "localhost"
				cfg.DpilotDB.Port = 3306
				cfg.DpilotDB.User = "testuser"
				cfg.DpilotDB.Password = "testpass"
				cfg.DpilotDB.ConnectTimeout = 10
			},
			checkFn: func(t *testing.T, connStr string) {
				expected := "testuser:testpass@tcp(localhost:3306)/dpilot"
				if !strings.Contains(connStr, expected) {
					t.Errorf("connection string should contain %q", expected)
				}
			},
		},
		{
			name:   "sqlite connection string",
			dbType: DBTypeSQLite,
			setup: func(cfg *configuration.EnvConfig) {
				cfg.DpilotDB.Type = DBTypeSQLite
			},
			checkFn: func(t *testing.T, connStr string) {
				if connStr != "./dpilot.db" {
					t.Errorf("connection string = %q, want %q", connStr, "./dpilot.db")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &configuration.EnvConfig{}
			tt.setup(config)
			conn := NewDBConnection(config)
			connStr := conn.GetDPilotConn()
			tt.checkFn(t, connStr)
		})
	}
}

func TestDBConnection_GetDBType(t *testing.T) {
	config := &configuration.EnvConfig{}
	config.DpilotDB.Type = DBTypeMySQL
	conn := NewDBConnection(config)
	if conn.GetDBType() != DBTypeMySQL {
		t.Errorf("GetDBType() = %q, want %q", conn.GetDBType(), DBTypeMySQL)
	}
}

func TestDBConnection_adaptSQL(t *testing.T) {
	tests := []struct {
		name     string
		dbType   string
		sqlStr   string
		expected string
	}{
		{
			name:     "postgres no adaptation",
			dbType:   DBTypePostgres,
			sqlStr:   "SELECT * FROM users WHERE id = $1",
			expected: "SELECT * FROM users WHERE id = $1",
		},
		{
			name:     "mysql adapts placeholders",
			dbType:   DBTypeMySQL,
			sqlStr:   "SELECT * FROM users WHERE id = $1",
			expected: "SELECT * FROM users WHERE id = ?",
		},
		{
			name:     "sqlite adapts placeholders",
			dbType:   DBTypeSQLite,
			sqlStr:   "SELECT * FROM users WHERE id = $1 AND name = $2",
			expected: "SELECT * FROM users WHERE id = ? AND name = ?",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &configuration.EnvConfig{}
			config.DpilotDB.Type = tt.dbType
			conn := NewDBConnection(config)
			result := conn.adaptSQL(tt.sqlStr)
			if result != tt.expected {
				t.Errorf("adaptSQL(%q) = %q, want %q", tt.sqlStr, result, tt.expected)
			}
		})
	}
}

func TestConnectionPool_Singleton(t *testing.T) {
	// Note: Since sync.Once is used, this test needs careful handling
	// We only test that GetConnectionPool returns normally
	config := &configuration.EnvConfig{}
	config.DpilotDB.Type = DBTypeSQLite

	var pool1, pool2 *ConnectionPool
	var err1, err2 error

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		// Note: First call initializes the singleton
		pool1, err1 = GetConnectionPool(config)
	}()

	go func() {
		defer wg.Done()
		pool2, err2 = GetConnectionPool(config)
	}()

	wg.Wait()

	if err1 != nil {
		t.Errorf("GetConnectionPool() error1 = %v", err1)
	}
	if err2 != nil {
		t.Errorf("GetConnectionPool() error2 = %v", err2)
	}
	if pool1 == nil {
		t.Error("pool1 is nil")
	}
	if pool2 == nil {
		t.Error("pool2 is nil")
	}
}

func TestConnectionPool_Close(t *testing.T) {
	// Test that Close method can be called without panic
	config := &configuration.EnvConfig{}
	config.DpilotDB.Type = DBTypeSQLite

	// Create a standalone ConnectionPool instance for testing
	pool := &ConnectionPool{
		config: config,
	}

	// Test that Close does not panic when dpilotPool is nil
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Close() panicked: %v", r)
			}
		}()
		_ = pool.Close()
	}()
}

func TestConnectionPool_GetSchedulerDB(t *testing.T) {
	config := &configuration.EnvConfig{}
	config.DpilotDB.Type = DBTypeSQLite

	pool := &ConnectionPool{
		config: config,
	}

	// Test that it returns nil when dpilotPool is nil
	db := pool.GetSchedulerDB()
	if db != nil {
		t.Error("GetSchedulerDB() should return nil when dpilotPool is nil")
	}
}

func TestConnectionPool_GetDpilotDB(t *testing.T) {
	config := &configuration.EnvConfig{}
	config.DpilotDB.Type = DBTypeSQLite

	pool := &ConnectionPool{
		config: config,
	}

	// Test that it returns nil when dpilotPool is nil
	db := pool.GetDpilotDB()
	if db != nil {
		t.Error("GetDpilotDB() should return nil when dpilotPool is nil")
	}
}