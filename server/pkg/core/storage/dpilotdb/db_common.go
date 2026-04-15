package dpilotdb

import (
	"database/sql"
	"fmt"

	"github.com/sohu-mptc/dpilot/server/cmd/dpilot/app/configuration"
	"github.com/sohu-mptc/dpilot/server/pkg/core/models"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb/pgmodels"
)

const (
	DBTypePostgres = "postgres"
	DBTypeMySQL    = "mysql"
	DBTypeSQLite   = "sqlite"
)

// DPilotDBInterface defines the interface that all database implementations must satisfy
type DPilotDBInterface interface {
	QueryAllJobs() ([]*models.Job, error)
	DeleteJobRelated(id string) error
	GetJobExecutionLastId(jobId string) (int64, error)
	AddOrUpdateJobExecutionLastId(jobId string, lastId int64) error
	IsFunctionExists(funcName string) bool
	CreateFunction1(funcName string, appId string) error
	DropFunction(funcName string) error
	QueryAllFunctions() ([]*pgmodels.DifyFuncEntity, error)
	QueryFunctionsLike(pattern string) ([]*pgmodels.DifyFuncEntity, error)
	GetUserByUsername(username string) (*pgmodels.User, error)
	GetUserByID(id int) (*pgmodels.User, error)
	GetAllUsers() ([]*pgmodels.User, error)
	CreateUser(req *pgmodels.UserCreateRequest) error
	UpdateUser(id int, req *pgmodels.UserUpdateRequest) error
	DeleteUser(id int) error
	ChangePassword(id int, oldPassword, newPassword string) error
	ResetPassword(id int, newPassword string) error
	ValidateCredentials(username, password string) (*pgmodels.User, error)
	ShouldShowDefaultAdminHint() (bool, error)
	GetDifyConfig() (*pgmodels.DifyConfig, error)
	SaveDifyConfig(config *pgmodels.DifyConfig) error
	GetN8NConfig() (*pgmodels.N8NConfig, error)
	SaveN8NConfig(config *pgmodels.N8NConfig) error
	GetAllJobs(page, pageSize int, status *int) ([]*pgmodels.Job, int, error)
	GetJobsByTeamName(teamName string, page, pageSize int, status *int) ([]*pgmodels.Job, int, error)
	GetJobByID(id int) (*pgmodels.Job, error)
	CreateJob(j *pgmodels.Job) error
	UpdateJob(j *pgmodels.Job) error
	UpdateJobStatus(id int, status int) error
	DeleteJob(id int) error
	BatchDeleteJobs(ids []int) (int, []map[string]interface{}, error)
	GetJobExecutionProgress(jobId int, projectionId int) (*models.JobExecutionProgress, error)
	GetJobExecutionProgressList(jobId int) ([]*models.JobExecutionProgress, error)
	InitJobExecutionProgress(jobId int, projectionId int, totalRows int64) error
	UpdateJobExecutionProgress(progress *models.JobExecutionProgress) error

	// Team management methods
	GetAllTeams() ([]*pgmodels.Team, error)
	GetTeamByName(name string) (*pgmodels.Team, error)
	CreateTeam(team *pgmodels.Team) error
	UpdateTeam(name string, req *pgmodels.TeamUpdateRequest) error
	DeleteTeam(name string) error
	IsTeamDeletable(name string) (bool, error)
	CountUsersInTeam(name string) (int, error)
	GetTeamMembers(name string) ([]int, error)

	// User-Team relationship methods
	GetUserTeams(userID int) ([]*pgmodels.Team, error)
	AddUserToTeam(userID int, teamName string) error
	UpdateUserTeamRole(userID int, teamName, teamRole string) error
	RemoveUserFromTeam(userID int, teamName string) error
	SetUserTeams(userID int, teamNames []string) error
	IsUserAdmin(userID int) (bool, error)
}

type DBConnection struct {
	config *configuration.EnvConfig
	driver string
	dbType string
}

// ManagedRows wraps sql.Rows and its underlying database connection to ensure proper lifecycle management
type ManagedRows struct {
	rows *sql.Rows
	db   *sql.DB
}

// Next calls the Next method of the underlying rows
func (mr *ManagedRows) Next() bool {
	if mr.rows == nil {
		return false
	}
	return mr.rows.Next()
}

// Scan calls the Scan method of the underlying rows
func (mr *ManagedRows) Scan(dest ...interface{}) error {
	if mr.rows == nil {
		return sql.ErrNoRows
	}
	return mr.rows.Scan(dest...)
}

// Err calls the Err method of the underlying rows
func (mr *ManagedRows) Err() error {
	if mr.rows == nil {
		return nil
	}
	return mr.rows.Err()
}

// Close closes rows and database connection
func (mr *ManagedRows) Close() error {
	if mr.rows != nil {
		_ = mr.rows.Close()
	}
	if mr.db != nil {
		return mr.db.Close()
	}
	return nil
}

// Rows returns the underlying sql.Rows (for compatibility)
func (mr *ManagedRows) Rows() *sql.Rows {
	return mr.rows
}

func sqlExecWithResult(dbConn *DBConnection, connStr, sqlStr string, args ...interface{}) (sql.Result, error) {
	db, err := sql.Open(dbConn.driver, connStr)
	if err != nil {
		return nil, err
	}
	defer db.Close()

	return db.Exec(sqlStr, args...)
}

func NewDBConnection(config *configuration.EnvConfig) *DBConnection {
	dbType := config.DpilotDB.Type
	if dbType == "" {
		dbType = DBTypeSQLite
	}
	driver := getDriverName(dbType)
	return &DBConnection{
		config: config,
		driver: driver,
		dbType: dbType,
	}
}

func getDriverName(dbType string) string {
	switch dbType {
	case DBTypeMySQL:
		return "mysql"
	case DBTypePostgres:
		return "postgres"
	case DBTypeSQLite:
		fallthrough
	default:
		return "sqlite"
	}
}

func (m *DBConnection) GetDPilotConn() string {
	switch m.dbType {
	case DBTypeMySQL:
		return m.getMySQLConn()
	case DBTypePostgres:
		return m.getPostgresConn()
	case DBTypeSQLite:
		fallthrough
	default:
		return m.getSQLiteConn()
	}
}

func (m *DBConnection) getPostgresConn() string {
	dpilotDbConfig := m.config.DpilotDB
	sslMode := "disable"
	if dpilotDbConfig.SslMode != "" {
		sslMode = dpilotDbConfig.SslMode
	}
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s connect_timeout=%d timezone=Asia/Shanghai",
		dpilotDbConfig.Host, dpilotDbConfig.Port, dpilotDbConfig.User, dpilotDbConfig.Password, "dpilot", sslMode, dpilotDbConfig.ConnectTimeout)
}

func (m *DBConnection) getMySQLConn() string {
	dpilotDbConfig := m.config.DpilotDB
	// user:password@tcp(host:port)/dbname?charset=utf8mb4&parseTime=True&loc=Local
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/dpilot?charset=utf8mb4&parseTime=True&loc=Asia%%2FShanghai&timeout=%ds",
		dpilotDbConfig.User, dpilotDbConfig.Password, dpilotDbConfig.Host, dpilotDbConfig.Port, dpilotDbConfig.ConnectTimeout)
}

func (m *DBConnection) getSQLiteConn() string {
	// SQLite uses file path, default in current directory
	return "./dpilot.db"
}

func (m *DBConnection) GetDBType() string {
	return m.dbType
}

// adaptSQL adapts SQL statements according to database type (parameter placeholders, etc.)
func (m *DBConnection) adaptSQL(sqlStr string) string {
	if m.dbType == DBTypePostgres {
		return sqlStr
	}
	// For MySQL and SQLite, replace placeholders like $1, $2 with ?
	return replacePlaceholders(sqlStr)
}

// replacePlaceholders replaces placeholders like $1, $2 with ?
func replacePlaceholders(sqlStr string) string {
	result := []byte{}
	inSingleQuote := false
	inDoubleQuote := false
	i := 0
	for i < len(sqlStr) {
		switch sqlStr[i] {
		case '\'':
			inSingleQuote = !inSingleQuote
			result = append(result, sqlStr[i])
		case '"':
			inDoubleQuote = !inDoubleQuote
			result = append(result, sqlStr[i])
		case '$':
			if !inSingleQuote && !inDoubleQuote && i+1 < len(sqlStr) && isDigit(sqlStr[i+1]) {
				// Replace $n with ?
				result = append(result, '?')
				i++ // 跳过 $
				for i < len(sqlStr) && isDigit(sqlStr[i]) {
					i++
				}
				continue
			}
			result = append(result, sqlStr[i])
		default:
			result = append(result, sqlStr[i])
		}
		i++
	}
	return string(result)
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func (m *DBConnection) ExecSql(connStr string, sqlStr string, args ...interface{}) error {
	db, err := sql.Open(m.driver, connStr)
	if err != nil {
		return err
	}
	defer func(db *sql.DB) {
		err = db.Close()
	}(db)

	_, err = db.Exec(sqlStr, args...)
	if err != nil {
		return err
	}
	return nil
}

func (m *DBConnection) ExecSqlInTransaction(connStr string, sqls []struct {
	query string
	args  []interface{}
}) error {
	db, err := sql.Open(m.driver, connStr)
	if err != nil {
		return err
	}
	defer func(db *sql.DB) {
		err = db.Close()
	}(db)

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	for _, sqlItem := range sqls {
		_, err = tx.Exec(sqlItem.query, sqlItem.args...)
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				return fmt.Errorf("tx rollback error: %v, original error: %v", rollbackErr, err)
			}
			return err
		}
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("tx commit error: %v", err)
	}
	return nil
}

func (m *DBConnection) QueryRow(connStr string, sqlStr string, args ...interface{}) (*sql.Row, error) {
	db, err := sql.Open(m.driver, connStr)
	if err != nil {
		return nil, err
	}
	// Note: cannot defer db.Close() here because *sql.Row's Scan() is called after function returns,
	// Closing db will cause Scan to report "sql: no rows in result set".
	// Here use SetMaxIdleConns(0) to ensure connection can be GC collected after Scan (db itself is closed by caller).
	// Correct approach: use ScanRow to complete query and scan in the same scope.
	db.SetMaxIdleConns(0)
	row := db.QueryRow(sqlStr, args...)
	return row, nil
}

// ScanRow completes query and scan within the same database connection lifecycle to avoid Scan failure due to early connection closure
func (m *DBConnection) ScanRow(connStr string, sqlStr string, dest []interface{}, args ...interface{}) error {
	db, err := sql.Open(m.driver, connStr)
	if err != nil {
		return err
	}
	defer db.Close()

	row := db.QueryRow(sqlStr, args...)
	return row.Scan(dest...)
}

// QueryRows returns ManagedRows, automatically manages database connection lifecycle
func (m *DBConnection) QueryRows(connStr string, sqlStr string, args ...interface{}) (*ManagedRows, error) {
	db, err := sql.Open(m.driver, connStr)
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(sqlStr, args...)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &ManagedRows{
		rows: rows,
		db:   db,
	}, nil
}