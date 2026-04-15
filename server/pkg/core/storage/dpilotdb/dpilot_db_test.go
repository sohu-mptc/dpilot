package dpilotdb

import (
	"testing"

	"github.com/sohu-mptc/dpilot/server/cmd/dpilot/app/configuration"
)

func TestNewDPilotDB(t *testing.T) {
	tests := []struct {
		name      string
		dbType    string
		checkType func(interface{}) bool
	}{
		{
			name:   "postgres db type",
			dbType: DBTypePostgres,
			checkType: func(impl interface{}) bool {
				_, ok := impl.(*PostgresDPilotDB)
				return ok
			},
		},
		{
			name:   "mysql db type",
			dbType: DBTypeMySQL,
			checkType: func(impl interface{}) bool {
				_, ok := impl.(*MySQLDPilotDB)
				return ok
			},
		},
		{
			name:   "sqlite db type",
			dbType: DBTypeSQLite,
			checkType: func(impl interface{}) bool {
				_, ok := impl.(*SQLiteDPilotDB)
				return ok
			},
		},
		{
			name:   "empty defaults to sqlite",
			dbType: "",
			checkType: func(impl interface{}) bool {
				_, ok := impl.(*SQLiteDPilotDB)
				return ok
			},
		},
		{
			name:   "unknown defaults to sqlite",
			dbType: "unknown",
			checkType: func(impl interface{}) bool {
				_, ok := impl.(*SQLiteDPilotDB)
				return ok
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &configuration.EnvConfig{}
			config.DpilotDB.Type = tt.dbType
			db := NewDPilotDB(config)
			if db == nil {
				t.Error("NewDPilotDB returned nil")
				return
			}
			if db.impl == nil {
				t.Error("db.impl is nil")
				return
			}
			// Verify type
			if !tt.checkType(db.impl) {
				t.Errorf("unexpected implementation type for dbType %q", tt.dbType)
			}
		})
	}
}

func TestNewPostgresDPilotDB(t *testing.T) {
	config := &configuration.EnvConfig{}
	config.DpilotDB.Type = DBTypePostgres
	config.DpilotDB.Host = "localhost"
	config.DpilotDB.Port = 5432
	config.DpilotDB.User = "test"
	config.DpilotDB.Password = "test"
	db := NewPostgresDPilotDB(config)
	if db == nil {
		t.Error("NewPostgresDPilotDB returned nil")
		return
	}
	if db.__connStr == "" {
		t.Error("db.__connStr is empty")
	}
	if db.dbConn == nil {
		t.Error("db.dbConn is nil")
	}
}

func TestNewMySQLDPilotDB(t *testing.T) {
	config := &configuration.EnvConfig{}
	config.DpilotDB.Type = DBTypeMySQL
	config.DpilotDB.Host = "localhost"
	config.DpilotDB.Port = 3306
	config.DpilotDB.User = "test"
	config.DpilotDB.Password = "test"
	db := NewMySQLDPilotDB(config)
	if db == nil {
		t.Error("NewMySQLDPilotDB returned nil")
		return
	}
	if db.__connStr == "" {
		t.Error("db.__connStr is empty")
	}
	if db.dbConn == nil {
		t.Error("db.dbConn is nil")
	}
}

func TestNewSQLiteDPilotDB(t *testing.T) {
	config := &configuration.EnvConfig{}
	config.DpilotDB.Type = DBTypeSQLite
	db := NewSQLiteDPilotDB(config)
	if db == nil {
		t.Error("NewSQLiteDPilotDB returned nil")
		return
	}
	if db.__connStr == "" {
		t.Error("db.__connStr is empty")
	}
	if db.dbConn == nil {
		t.Error("db.dbConn is nil")
	}
}

func TestInterfaceImplementation(t *testing.T) {
	// Verify all implementations satisfy DPilotDBInterface
	var _ DPilotDBInterface = (*PostgresDPilotDB)(nil)
	var _ DPilotDBInterface = (*MySQLDPilotDB)(nil)
	var _ DPilotDBInterface = (*SQLiteDPilotDB)(nil)
	// If compilation passes, interface implementation is correct
}