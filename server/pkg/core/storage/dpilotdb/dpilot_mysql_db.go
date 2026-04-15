package dpilotdb

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/sohu-mptc/dpilot/server/cmd/dpilot/app/configuration"
	coreerrors "github.com/sohu-mptc/dpilot/server/pkg/core/errors"
	"github.com/sohu-mptc/dpilot/server/pkg/core/models"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb/pgmodels"
	"github.com/sohu-mptc/dpilot/server/pkg/utils/jwtutils"
	"gopkg.in/yaml.v3"
	"k8s.io/klog/v2"
)

type MySQLDPilotDB struct {
	__connStr string
	dbConn    *DBConnection
}

func NewMySQLDPilotDB(config *configuration.EnvConfig) *MySQLDPilotDB {
	db := NewDBConnection(config)
	return &MySQLDPilotDB{
		__connStr: db.GetDPilotConn(),
		dbConn:    db,
	}
}

func (m *MySQLDPilotDB) QueryAllJobs() ([]*models.Job, error) {
	sqlStr := `SELECT id, title, content, created_by, created_at, updated_at, status FROM job WHERE status = 1`

	rows, err := m.dbConn.QueryRows(m.__connStr, sqlStr)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	jobs := make([]*models.Job, 0)
	for rows.Next() {
		var id int
		var title sql.NullString
		var content string
		var createdBy sql.NullString
		var createdAt, updatedAt time.Time
		var status int

		err = rows.Scan(&id, &title, &content, &createdBy, &createdAt, &updatedAt, &status)
		if err != nil {
			klog.ErrorS(err, "ScanJobRowFailed")
			continue
		}

		// Parse YAML content
		var job models.Job
		if err := yaml.Unmarshal([]byte(content), &job); err != nil {
			klog.ErrorS(err, "UnmarshalJobYamlFailed", "JobId", id, "Content", content)
			continue
		}

		// Set job id
		job.SetId(id)

		jobs = append(jobs, &job)
	}

	return jobs, nil
}

func (m *MySQLDPilotDB) DeleteJobRelated(id string) error {
	sqls := []struct {
		query string
		args  []interface{}
	}{
		{"DELETE FROM job WHERE id=?", []interface{}{id}},
		{"DELETE FROM execute_record WHERE job_id = ?", []interface{}{id}},
	}
	err := m.dbConn.ExecSqlInTransaction(m.__connStr, sqls)
	if err != nil {
		return err
	}
	return nil
}

// GetJobExecutionLastId - Execute Record
func (m *MySQLDPilotDB) GetJobExecutionLastId(jobId string) (int64, error) {
	sqlStr := `SELECT last_id FROM execute_record WHERE job_id = ?`
	var lastId int64
	err := m.dbConn.ScanRow(m.__connStr, sqlStr, []interface{}{&lastId}, jobId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return -1, err
	}
	return lastId, nil
}

func (m *MySQLDPilotDB) AddOrUpdateJobExecutionLastId(jobId string, lastId int64) error {
	// MySQL uses ON DUPLICATE KEY UPDATE
	sqlStr := "INSERT INTO execute_record(job_id, last_id) VALUES (?, ?) ON DUPLICATE KEY UPDATE last_id = VALUES(last_id)"
	return m.dbConn.ExecSql(m.__connStr, sqlStr, jobId, lastId)
}

func (m *MySQLDPilotDB) IsFunctionExists(funcName string) bool {
	sqlStr := "SELECT name FROM dify_func WHERE name = ? LIMIT 1"
	var name string
	err := m.dbConn.ScanRow(m.__connStr, sqlStr, []interface{}{&name}, funcName)
	return err == nil
}

// CreateFunction - Create a function, writes (funcName, appId) to dify_func table
func (m *MySQLDPilotDB) CreateFunction1(funcName string, appId string) error {
	sqlStr := "INSERT INTO dify_func(name, app_id) VALUES (?, ?)"
	return m.dbConn.ExecSql(m.__connStr, sqlStr, funcName, appId)
}

func (m *MySQLDPilotDB) DropFunction(funcName string) error {
	sqlStr := "DELETE FROM dify_func WHERE name = ?"
	return m.dbConn.ExecSql(m.__connStr, sqlStr, funcName)
}

func (m *MySQLDPilotDB) QueryAllFunctions() ([]*pgmodels.DifyFuncEntity, error) {
	sqlStr := "SELECT name, app_id, created_time FROM dify_func ORDER BY created_time DESC"
	return m.doQueryFunctions(sqlStr)
}

func (m *MySQLDPilotDB) QueryFunctionsLike(pattern string) ([]*pgmodels.DifyFuncEntity, error) {
	sqlStr := "SELECT name, app_id, created_time FROM dify_func WHERE name LIKE ? ORDER BY created_time DESC"
	return m.doQueryFunctions(sqlStr, pattern)
}

func (m *MySQLDPilotDB) doQueryFunctions(sqlStr string, args ...interface{}) ([]*pgmodels.DifyFuncEntity, error) {
	rows, err := m.dbConn.QueryRows(m.__connStr, sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer func(rows *ManagedRows) {
		_ = rows.Close()
	}(rows)

	functions := make([]*pgmodels.DifyFuncEntity, 0)
	for rows.Next() {
		funcEntity := pgmodels.DifyFuncEntity{}
		err = rows.Scan(&funcEntity.Name, &funcEntity.AppId, &funcEntity.CreatedTime)
		if err != nil {
			return nil, err
		}
		functions = append(functions, &funcEntity)
	}
	return functions, nil
}

// ///// Users
// GetUserByUsername Get user by username
func (m *MySQLDPilotDB) GetUserByUsername(username string) (*pgmodels.User, error) {
	sqlStr := `SELECT id, username, password, role, email, must_change_password, created_at, updated_at
			  FROM users WHERE username = ?`

	user := pgmodels.User{}
	err := m.dbConn.ScanRow(m.__connStr, sqlStr,
		[]interface{}{&user.ID, &user.Username, &user.Password, &user.Role, &user.Email, &user.MustChangePassword, &user.CreatedAt, &user.UpdatedAt},
		username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, coreerrors.ErrUserNotFound
		}
		klog.ErrorS(err, "GetUserByUsernameFailed", "username", username)
		return nil, err
	}

	// Load user's teams
	teams, err := m.GetUserTeams(user.ID)
	if err == nil {
		user.Teams = teams
	}

	return &user, nil
}

// GetUserByID Get user by ID
func (m *MySQLDPilotDB) GetUserByID(id int) (*pgmodels.User, error) {
	sqlStr := `SELECT id, username, password, role, email, must_change_password, created_at, updated_at
			  FROM users WHERE id = ?`

	user := pgmodels.User{}
	err := m.dbConn.ScanRow(m.__connStr, sqlStr,
		[]interface{}{&user.ID, &user.Username, &user.Password, &user.Role, &user.Email, &user.MustChangePassword, &user.CreatedAt, &user.UpdatedAt},
		id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, coreerrors.ErrUserNotFound
		}
		klog.ErrorS(err, "GetUserByIDFailed", "id", id)
		return nil, err
	}

	// Load user's teams
	teams, err := m.GetUserTeams(user.ID)
	if err == nil {
		user.Teams = teams
	}

	return &user, nil
}

// GetAllUsers Get all users
func (m *MySQLDPilotDB) GetAllUsers() ([]*pgmodels.User, error) {
	sqlStr := `SELECT id, username, role, email, must_change_password, created_at, updated_at
			  FROM users ORDER BY created_at DESC`

	rows, err := m.dbConn.QueryRows(m.__connStr, sqlStr)
	if err != nil {
		return nil, err
	}
	defer func(rows *ManagedRows) {
		_ = rows.Close()
	}(rows)

	users := make([]*pgmodels.User, 0)
	for rows.Next() {
		user := pgmodels.User{}
		err = rows.Scan(&user.ID, &user.Username, &user.Role, &user.Email, &user.MustChangePassword, &user.CreatedAt, &user.UpdatedAt)
		if err != nil {
			return nil, err
		}
		// Load user's teams
		teams, err := m.GetUserTeams(user.ID)
		if err == nil {
			user.Teams = teams
		}
		users = append(users, &user)
	}

	return users, nil
}

// CreateUser Create user
func (m *MySQLDPilotDB) CreateUser(req *pgmodels.UserCreateRequest) error {
	// Check if username already exists
	_, err := m.GetUserByUsername(req.Username)
	if err == nil {
		return coreerrors.ErrUsernameExists
	}

	// Hash password
	hashedPassword, err := jwtutils.HashPassword(req.Password)
	if err != nil {
		return err
	}

	sqlStr := `INSERT INTO users (username, password, role, email)
			  VALUES (?, ?, ?, ?)`

	err = m.dbConn.ExecSql(m.__connStr, sqlStr, req.Username, hashedPassword, pgmodels.RoleUser, req.Email)
	if err != nil {
		return err
	}

	// Get the created user ID and add to teams
	user, err := m.GetUserByUsername(req.Username)
	if err != nil {
		return err
	}

	// Add user to all specified teams
	for _, teamName := range req.TeamNames {
		if req.IsTeamAdmin {
			err = m.addUserToTeamWithRole(user.ID, teamName, pgmodels.TeamRoleAdmin)
		} else {
			err = m.AddUserToTeam(user.ID, teamName)
		}
		if err != nil {
			return err
		}
	}

	return nil
}

// UpdateUser Update user information
func (m *MySQLDPilotDB) UpdateUser(id int, req *pgmodels.UserUpdateRequest) error {
	// Build dynamic update query
	var args []interface{}
	var setClauses []string
	argIndex := 1

	if req.Email != "" {
		setClauses = append(setClauses, fmt.Sprintf("email = ?"))
		args = append(args, req.Email)
		argIndex++
	}

	if req.TeamNames != nil {
		// User teams will be updated via separate operation
	}

	if len(setClauses) > 0 {
		setClauses = append(setClauses, fmt.Sprintf("updated_at = NOW()"))
		sqlStr := fmt.Sprintf(`UPDATE users SET %s WHERE id = ?`, strings.Join(setClauses, ", "))
		args = append(args, id)
		err := m.dbConn.ExecSql(m.__connStr, sqlStr, args...)
		if err != nil {
			return err
		}
	}

	// Update team relationships if provided
	if req.TeamNames != nil {
		err := m.SetUserTeams(id, req.TeamNames)
		if err != nil {
			return err
		}
	}

	return nil
}

// DeleteUser Delete user
func (m *MySQLDPilotDB) DeleteUser(id int) error {
	// First remove all team relationships
	sqlStr := `DELETE FROM user_teams WHERE user_id = ?`
	err := m.dbConn.ExecSql(m.__connStr, sqlStr, id)
	if err != nil {
		return err
	}

	// Then delete the user
	sqlStr = `DELETE FROM users WHERE id = ?`
	return m.dbConn.ExecSql(m.__connStr, sqlStr, id)
}

// ChangePassword Change password
func (m *MySQLDPilotDB) ChangePassword(id int, oldPassword, newPassword string) error {
	user, err := m.GetUserByID(id)
	if err != nil {
		return err
	}

	// Verify old password
	if !jwtutils.CheckPassword(oldPassword, user.Password) {
		return coreerrors.ErrWrongOldPassword
	}

	// Hash new password
	hashedPassword, err := jwtutils.HashPassword(newPassword)
	if err != nil {
		return err
	}

	sqlStr := `UPDATE users
			  SET password = ?, must_change_password = CASE WHEN username = 'admin' THEN FALSE ELSE must_change_password END, updated_at = NOW()
			  WHERE id = ?`

	return m.dbConn.ExecSql(m.__connStr, sqlStr, hashedPassword, id)
}

// ResetPassword Reset password (admin operation)
func (m *MySQLDPilotDB) ResetPassword(id int, newPassword string) error {
	// Hash new password
	hashedPassword, err := jwtutils.HashPassword(newPassword)
	if err != nil {
		return err
	}

	sqlStr := `UPDATE users SET password = ?, updated_at = NOW()
			  WHERE id = ?`

	return m.dbConn.ExecSql(m.__connStr, sqlStr, hashedPassword, id)
}

// ValidateCredentials Validate user credentials
func (m *MySQLDPilotDB) ValidateCredentials(username, password string) (*pgmodels.User, error) {
	user, err := m.GetUserByUsername(username)
	if err != nil {
		return nil, coreerrors.ErrInvalidCredentials
	}

	if !jwtutils.CheckPassword(password, user.Password) {
		return nil, coreerrors.ErrInvalidCredentials
	}

	// Load user's teams
	teams, err := m.GetUserTeams(user.ID)
	if err == nil {
		user.Teams = teams
	}

	return user, nil
}

func (m *MySQLDPilotDB) ShouldShowDefaultAdminHint() (bool, error) {
	sqlStr := `SELECT must_change_password FROM users WHERE username = 'admin' LIMIT 1`

	var showHint bool
	err := m.dbConn.ScanRow(m.__connStr, sqlStr, []interface{}{&showHint})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	return showHint, nil
}

// ///// Team methods

// GetAllTeams Get all teams
func (m *MySQLDPilotDB) GetAllTeams() ([]*pgmodels.Team, error) {
	sqlStr := `SELECT id, name, title, created_at, updated_at
			  FROM teams ORDER BY created_at DESC`

	rows, err := m.dbConn.QueryRows(m.__connStr, sqlStr)
	if err != nil {
		return nil, err
	}
	defer func(rows *ManagedRows) {
		_ = rows.Close()
	}(rows)

	teams := make([]*pgmodels.Team, 0)
	for rows.Next() {
		team := pgmodels.Team{}
		err = rows.Scan(&team.ID, &team.Name, &team.Title, &team.CreatedAt, &team.UpdatedAt)
		if err != nil {
			return nil, err
		}
		teams = append(teams, &team)
	}

	return teams, nil
}

// GetTeamByName Get team by name
func (m *MySQLDPilotDB) GetTeamByName(name string) (*pgmodels.Team, error) {
	sqlStr := `SELECT id, name, title, created_at, updated_at
			  FROM teams WHERE name = ?`

	team := pgmodels.Team{}
	err := m.dbConn.ScanRow(m.__connStr, sqlStr,
		[]interface{}{&team.ID, &team.Name, &team.Title, &team.CreatedAt, &team.UpdatedAt},
		name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, coreerrors.ErrTeamNotFound
		}
		klog.ErrorS(err, "GetTeamByNameFailed", "name", name)
		return nil, err
	}
	return &team, nil
}

// CreateTeam Create team
func (m *MySQLDPilotDB) CreateTeam(team *pgmodels.Team) error {
	// Check if name already exists
	_, err := m.GetTeamByName(team.Name)
	if err == nil {
		return coreerrors.ErrTeamNameExists
	}

	sqlStr := `INSERT INTO teams (name, title) VALUES (?, ?)`

	return m.dbConn.ExecSql(m.__connStr, sqlStr, team.Name, team.Title)
}

// UpdateTeam Update team
func (m *MySQLDPilotDB) UpdateTeam(name string, req *pgmodels.TeamUpdateRequest) error {
	// Prepare SQL operation list
	var sqls []struct {
		query string
		args  []interface{}
	}

	existingRoles := map[int]string{}
	if req.MemberIDs != nil {
		var err error
		existingRoles, err = m.getTeamMemberRoles(name)
		if err != nil {
			return err
		}
	}

	// Add SQL for updating title
	sqls = append(sqls, struct {
		query string
		args  []interface{}
	}{
		query: `UPDATE teams SET title = ?, updated_at = NOW() WHERE name = ?`,
		args:  []interface{}{req.Title, name},
	})

	// If MemberIDs provided, add member update operations
	if req.MemberIDs != nil {
		// First delete all existing member relationships
		sqls = append(sqls, struct {
			query string
			args  []interface{}
		}{
			query: `DELETE FROM user_teams WHERE team_name = ?`,
			args:  []interface{}{name},
		})

		// Add new member relationships
		for _, userID := range req.MemberIDs {
			role := existingRoles[userID]
			if role == "" {
				role = pgmodels.TeamRoleMember
			}
			sqls = append(sqls, struct {
				query string
				args  []interface{}
			}{
				query: `INSERT IGNORE INTO user_teams (user_id, team_name, team_role) VALUES (?, ?, ?)`,
				args:  []interface{}{userID, name, role},
			})
		}
	}

	// Execute transaction
	return m.dbConn.ExecSqlInTransaction(m.__connStr, sqls)
}

// DeleteTeam Delete team
func (m *MySQLDPilotDB) DeleteTeam(name string) error {
	sqlStr := `DELETE FROM teams WHERE name = ?`

	return m.dbConn.ExecSql(m.__connStr, sqlStr, name)
}

// IsTeamDeletable Check if team can be deleted
func (m *MySQLDPilotDB) IsTeamDeletable(name string) (bool, error) {
	// Cannot delete admin team
	if name == pgmodels.DefaultAdminTeamName {
		return false, nil
	}

	// Check if team has users
	count, err := m.CountUsersInTeam(name)
	if err != nil {
		return false, err
	}

	return count == 0, nil
}

// CountUsersInTeam Count number of users in team
func (m *MySQLDPilotDB) CountUsersInTeam(name string) (int, error) {
	sqlStr := `SELECT COUNT(*) FROM user_teams WHERE team_name = ?`

	var count int
	err := m.dbConn.ScanRow(m.__connStr, sqlStr, []interface{}{&count}, name)
	if err != nil {
		return 0, err
	}

	return count, nil
}

// GetTeamMembers Get all member IDs of team
func (m *MySQLDPilotDB) GetTeamMembers(name string) ([]int, error) {
	sqlStr := `SELECT user_id FROM user_teams WHERE team_name = ?`

	rows, err := m.dbConn.QueryRows(m.__connStr, sqlStr, name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var userIDs []int
	for rows.Next() {
		var userID int
		if err := rows.Scan(&userID); err != nil {
			return nil, err
		}
		userIDs = append(userIDs, userID)
	}

	return userIDs, nil
}

// ////// User-Team relationship methods

// GetUserTeams Get all teams of user
func (m *MySQLDPilotDB) GetUserTeams(userID int) ([]*pgmodels.Team, error) {
	sqlStr := `SELECT t.id, t.name, t.title, ut.team_role, t.created_at, t.updated_at
			  FROM teams t
			  JOIN user_teams ut ON t.name = ut.team_name
			  WHERE ut.user_id = ?
			  ORDER BY t.created_at DESC`

	rows, err := m.dbConn.QueryRows(m.__connStr, sqlStr, userID)
	if err != nil {
		return nil, err
	}
	defer func(rows *ManagedRows) {
		_ = rows.Close()
	}(rows)

	teams := make([]*pgmodels.Team, 0)
	for rows.Next() {
		team := pgmodels.Team{}
		err = rows.Scan(&team.ID, &team.Name, &team.Title, &team.TeamRole, &team.CreatedAt, &team.UpdatedAt)
		if err != nil {
			return nil, err
		}
		teams = append(teams, &team)
	}

	return teams, nil
}

// AddUserToTeam Add user to team
func (m *MySQLDPilotDB) AddUserToTeam(userID int, teamName string) error {
	return m.addUserToTeamWithRole(userID, teamName, pgmodels.TeamRoleMember)
}

func (m *MySQLDPilotDB) addUserToTeamWithRole(userID int, teamName, teamRole string) error {
	sqlStr := `INSERT IGNORE INTO user_teams (user_id, team_name, team_role) VALUES (?, ?, ?)`

	return m.dbConn.ExecSql(m.__connStr, sqlStr, userID, teamName, teamRole)
}

func (m *MySQLDPilotDB) UpdateUserTeamRole(userID int, teamName, teamRole string) error {
	sqlStr := `UPDATE user_teams SET team_role = ? WHERE user_id = ? AND team_name = ?`
	return m.dbConn.ExecSql(m.__connStr, sqlStr, teamRole, userID, teamName)
}

// RemoveUserFromTeam Remove user from team
func (m *MySQLDPilotDB) RemoveUserFromTeam(userID int, teamName string) error {
	sqlStr := `DELETE FROM user_teams WHERE user_id = ? AND team_name = ?`

	return m.dbConn.ExecSql(m.__connStr, sqlStr, userID, teamName)
}

// SetUserTeams Set all teams for user (removes old relationships, adds new ones)
func (m *MySQLDPilotDB) SetUserTeams(userID int, teamNames []string) error {
	existingRoles, err := m.getUserTeamRoles(userID)
	if err != nil {
		return err
	}

	// First remove all existing relationships
	sqlStr := `DELETE FROM user_teams WHERE user_id = ?`
	err = m.dbConn.ExecSql(m.__connStr, sqlStr, userID)
	if err != nil {
		return err
	}

	// Add new relationships
	for _, teamName := range teamNames {
		role := existingRoles[teamName]
		if role == "" {
			role = pgmodels.TeamRoleMember
		}
		err = m.addUserToTeamWithRole(userID, teamName, role)
		if err != nil {
			return err
		}
	}

	return nil
}

func (m *MySQLDPilotDB) getUserTeamRoles(userID int) (map[string]string, error) {
	sqlStr := `SELECT team_name, team_role FROM user_teams WHERE user_id = ?`

	rows, err := m.dbConn.QueryRows(m.__connStr, sqlStr, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	roles := make(map[string]string)
	for rows.Next() {
		var teamName string
		var teamRole string
		if err := rows.Scan(&teamName, &teamRole); err != nil {
			return nil, err
		}
		roles[teamName] = teamRole
	}

	return roles, nil
}

func (m *MySQLDPilotDB) getTeamMemberRoles(teamName string) (map[int]string, error) {
	sqlStr := `SELECT user_id, team_role FROM user_teams WHERE team_name = ?`

	rows, err := m.dbConn.QueryRows(m.__connStr, sqlStr, teamName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	roles := make(map[int]string)
	for rows.Next() {
		var userID int
		var teamRole string
		if err := rows.Scan(&userID, &teamRole); err != nil {
			return nil, err
		}
		roles[userID] = teamRole
	}

	return roles, nil
}

// IsUserAdmin Check if user is platform admin
func (m *MySQLDPilotDB) IsUserAdmin(userID int) (bool, error) {
	sqlStr := `SELECT COUNT(*) FROM users WHERE id = ? AND role = ?`

	var count int
	err := m.dbConn.ScanRow(m.__connStr, sqlStr, []interface{}{&count}, userID, pgmodels.RoleSysAdmin)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

// ////// Service Config

// GetDifyConfig Get Dify configuration
func (m *MySQLDPilotDB) GetDifyConfig() (*pgmodels.DifyConfig, error) {
	sqlStr := `SELECT id, platform_url, db_datasource, db_host, db_port, db_user,
			  db_password, created_at, updated_at
			  FROM dify_config LIMIT 1`

	config := pgmodels.DifyConfig{}
	err := m.dbConn.ScanRow(m.__connStr, sqlStr,
		[]interface{}{&config.ID, &config.PlatformURL, &config.DBDatasource, &config.DBHost,
			&config.DBPort, &config.DBUser, &config.DBPassword,
			&config.CreatedAt, &config.UpdatedAt})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, coreerrors.ErrDifyConfigNotFound
		}
		klog.ErrorS(err, "GetDifyConfigFailed")
		return nil, err
	}
	return &config, nil
}

// SaveDifyConfig Save or update Dify configuration
func (m *MySQLDPilotDB) SaveDifyConfig(config *pgmodels.DifyConfig) error {
	// Check if configuration already exists
	existing, err := m.GetDifyConfig()

	if err != nil && !errors.Is(err, coreerrors.ErrDifyConfigNotFound) {
		return err
	}

	if existing != nil {
		// If password not provided by frontend (empty string or ******), keep original password in database
		if config.DBPassword == "" || config.DBPassword == "******" {
			config.DBPassword = existing.DBPassword
		}
		// Update existing configuration
		sqlStr := `UPDATE dify_config SET
				  platform_url = ?, db_datasource = ?, db_host = ?, db_port = ?,
				  db_user = ?, db_password = ?, updated_at = NOW()
				  WHERE id = ?`

		return m.dbConn.ExecSql(m.__connStr, sqlStr, config.PlatformURL, config.DBDatasource,
			config.DBHost, config.DBPort, config.DBUser, config.DBPassword,
			existing.ID)
	}

	// Insert new configuration
	sqlStr := `INSERT INTO dify_config (platform_url, db_datasource, db_host, db_port,
			  db_user, db_password) VALUES (?, ?, ?, ?, ?, ?)`

	return m.dbConn.ExecSql(m.__connStr, sqlStr, config.PlatformURL, config.DBDatasource,
		config.DBHost, config.DBPort, config.DBUser, config.DBPassword)
}

// GetN8NConfig Get N8N configuration
func (m *MySQLDPilotDB) GetN8NConfig() (*pgmodels.N8NConfig, error) {
	sqlStr := `SELECT id, platform_url, enabled, created_at, updated_at
			  FROM n8n_config LIMIT 1`

	config := pgmodels.N8NConfig{}
	err := m.dbConn.ScanRow(m.__connStr, sqlStr,
		[]interface{}{&config.ID, &config.PlatformURL, &config.Enabled,
			&config.CreatedAt, &config.UpdatedAt})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, coreerrors.ErrN8NConfigNotFound
		}
		klog.ErrorS(err, "GetN8NConfigFailed")
		return nil, err
	}
	return &config, nil
}

// SaveN8NConfig Save or update N8N configuration
func (m *MySQLDPilotDB) SaveN8NConfig(config *pgmodels.N8NConfig) error {
	// Check if configuration already exists
	existing, err := m.GetN8NConfig()

	if err != nil && !errors.Is(err, coreerrors.ErrN8NConfigNotFound) {
		return err
	}

	if existing != nil {
		// Update existing configuration
		sqlStr := `UPDATE n8n_config SET
				  platform_url = ?, enabled = ?, updated_at = NOW()
				  WHERE id = ?`
		return m.dbConn.ExecSql(m.__connStr, sqlStr, config.PlatformURL, config.Enabled, existing.ID)
	}

	// Insert new configuration
	sqlStr := `INSERT INTO n8n_config (platform_url, enabled) VALUES (?, ?)`
	return m.dbConn.ExecSql(m.__connStr, sqlStr, config.PlatformURL, config.Enabled)
}

// /////////// JOB

// GetAllJobs Get all job list (supports pagination and status filtering)
func (m *MySQLDPilotDB) GetAllJobs(page, pageSize int, status *int) ([]*pgmodels.Job, int, error) {
	offset := (page - 1) * pageSize

	// Build query conditions
	whereClause := ""
	args := []interface{}{}
	if status != nil {
		whereClause = " WHERE status = ?"
		args = append(args, *status)
	}

	// Query total count
	var total int
	countQuery := `SELECT COUNT(*) FROM job` + whereClause
	countArgs := args
	if err := m.dbConn.ScanRow(m.__connStr, countQuery, []interface{}{&total}, countArgs...); err != nil {
		klog.ErrorS(err, "QueryJobTotalCountFailed")
		return nil, 0, err
	}

	// Query paginated data
	sqlStr := `
		SELECT id, title, content, created_by, created_at, updated_at, status, team_name
		FROM job
	` + whereClause + `
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`
	args = append(args, pageSize, offset)

	rows, err := m.dbConn.QueryRows(m.__connStr, sqlStr, args...)
	if err != nil {
		return nil, 0, err
	}
	defer func(rows *ManagedRows) {
		_ = rows.Close()
	}(rows)

	jobs := make([]*pgmodels.Job, 0)
	for rows.Next() {
		j := pgmodels.Job{}
		err = rows.Scan(&j.ID, &j.Title, &j.Content, &j.CreatedBy, &j.CreatedAt, &j.UpdatedAt, &j.Status, &j.TeamName)
		if err != nil {
			return nil, 0, err
		}
		jobs = append(jobs, &j)
	}

	return jobs, total, nil
}

// GetJobsByTeamName Get job list by team name
func (m *MySQLDPilotDB) GetJobsByTeamName(teamName string, page, pageSize int, status *int) ([]*pgmodels.Job, int, error) {
	offset := (page - 1) * pageSize

	// Build query conditions
	whereClause := " WHERE team_name = ?"
	args := []interface{}{teamName}

	if status != nil {
		whereClause += " AND status = ?"
		args = append(args, *status)
	}

	// Query total count
	var total int
	countQuery := `SELECT COUNT(*) FROM job` + whereClause
	countArgs := args
	if err := m.dbConn.ScanRow(m.__connStr, countQuery, []interface{}{&total}, countArgs...); err != nil {
		klog.ErrorS(err, "QueryTeamJobTotalCountFailed", "teamName", teamName)
		return nil, 0, err
	}

	// Query paginated data
	sqlStr := `
		SELECT id, title, content, created_by, created_at, updated_at, status, team_name
		FROM job
	` + whereClause + `
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`
	args = append(args, pageSize, offset)

	rows, err := m.dbConn.QueryRows(m.__connStr, sqlStr, args...)
	if err != nil {
		return nil, 0, err
	}
	defer func(rows *ManagedRows) {
		_ = rows.Close()
	}(rows)

	jobs := make([]*pgmodels.Job, 0)
	for rows.Next() {
		j := pgmodels.Job{}
		err = rows.Scan(&j.ID, &j.Title, &j.Content, &j.CreatedBy, &j.CreatedAt, &j.UpdatedAt, &j.Status, &j.TeamName)
		if err != nil {
			return nil, 0, err
		}
		jobs = append(jobs, &j)
	}

	return jobs, total, nil
}

// GetJobByID Get job information by ID
func (m *MySQLDPilotDB) GetJobByID(id int) (*pgmodels.Job, error) {
	sqlStr := `
		SELECT id, title, content, created_by, created_at, updated_at, status, team_name
		FROM job
		WHERE id = ?
	`

	j := pgmodels.Job{}
	err := m.dbConn.ScanRow(m.__connStr, sqlStr,
		[]interface{}{&j.ID, &j.Title, &j.Content, &j.CreatedBy, &j.CreatedAt, &j.UpdatedAt, &j.Status, &j.TeamName},
		id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, coreerrors.ErrJobNotFound
		}
		klog.ErrorS(err, "GetJobByIDFailed", "id", id)
		return nil, err
	}
	return &j, nil
}

// CreateJob Create new job
func (m *MySQLDPilotDB) CreateJob(j *pgmodels.Job) error {
	sqlStr := `
		INSERT INTO job (title, content, created_by, created_at, updated_at, status, team_name)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	now := time.Now()
	result, err := sqlExecWithResult(m.dbConn, m.__connStr, sqlStr,
		j.Title, j.Content, j.CreatedBy, now, now, j.Status, j.TeamName)
	if err != nil {
		klog.ErrorS(err, "CreateJobFailed")
		return err
	}

	insertID, err := result.LastInsertId()
	if err != nil {
		klog.ErrorS(err, "GetLastInsertIdFailed")
		return err
	}
	j.ID = int(insertID)
	j.CreatedAt = now
	j.UpdatedAt = now
	return nil
}

// UpdateJob Update job
func (m *MySQLDPilotDB) UpdateJob(j *pgmodels.Job) error {
	sqlStr := `
		UPDATE job
		SET title = ?, content = ?, updated_at = ?
		WHERE id = ?
	`

	j.UpdatedAt = time.Now()
	return m.dbConn.ExecSql(m.__connStr, sqlStr, j.Title, j.Content, j.UpdatedAt, j.ID)
}

// UpdateJobStatus Update job status
func (m *MySQLDPilotDB) UpdateJobStatus(id int, status int) error {
	sqlStr := `
		UPDATE job
		SET status = ?, updated_at = ?
		WHERE id = ?
	`

	return m.dbConn.ExecSql(m.__connStr, sqlStr, status, time.Now(), id)
}

// DeleteJob Delete job
func (m *MySQLDPilotDB) DeleteJob(id int) error {
	// First check job status
	job, err := m.GetJobByID(id)
	if err != nil {
		return err
	}

	if job.Status == 1 {
		return coreerrors.ErrJobRunningCannotDelete
	}

	sqlStr := `DELETE FROM job WHERE id = ?`
	return m.dbConn.ExecSql(m.__connStr, sqlStr, id)
}

// BatchDeleteJobs Batch delete jobs
func (m *MySQLDPilotDB) BatchDeleteJobs(ids []int) (int, []map[string]interface{}, error) {
	successCount := 0
	failedJobs := make([]map[string]interface{}, 0)

	for _, id := range ids {
		// Check job status
		job, err := m.GetJobByID(id)
		if err != nil {
			failedJobs = append(failedJobs, map[string]interface{}{
				"id":            id,
				"reason_code":   "job.batch_delete.reason.not_found",
				"reason_params": map[string]interface{}{},
			})
			continue
		}

		if job.Status == 1 {
			failedJobs = append(failedJobs, map[string]interface{}{
				"id":            id,
				"title":         job.Title,
				"reason_code":   "job.batch_delete.reason.running",
				"reason_params": map[string]interface{}{},
			})
			continue
		}

		// Delete job
		sqlStr := `DELETE FROM job WHERE id = ?`
		if err := m.dbConn.ExecSql(m.__connStr, sqlStr, id); err != nil {
			failedJobs = append(failedJobs, map[string]interface{}{
				"id":            id,
				"title":         job.Title,
				"reason_code":   "job.batch_delete.reason.delete_failed",
				"reason_params": map[string]interface{}{"reason": err.Error()},
			})
			continue
		}

		successCount++
	}

	return successCount, failedJobs, nil
}

// /////////// Job Execution Progress

// GetJobExecutionProgress Get job execution progress
func (m *MySQLDPilotDB) GetJobExecutionProgress(jobId int, projectionId int) (*models.JobExecutionProgress, error) {
	sqlStr := `SELECT id, job_id, projection_id, total_rows, pending_rows, loading_rows,
			  processing_rows, completed_rows, success_rows, failed_rows, created_at, updated_at
			  FROM job_execution_progress
			  WHERE job_id = ? AND projection_id = ?`

	progress := models.JobExecutionProgress{}
	err := m.dbConn.ScanRow(m.__connStr, sqlStr,
		[]interface{}{&progress.Id, &progress.JobId, &progress.ProjectionId, &progress.TotalRows,
			&progress.PendingRows, &progress.LoadingRows, &progress.ProcessingRows,
			&progress.CompletedRows, &progress.SuccessRows, &progress.FailedRows,
			&progress.CreatedAt, &progress.UpdatedAt},
		jobId, projectionId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		klog.ErrorS(err, "GetJobExecutionProgressFailed", "jobId", jobId, "projectionId", projectionId)
		return nil, err
	}
	return &progress, nil
}

// GetJobExecutionProgressList Get progress of all projections for job
func (m *MySQLDPilotDB) GetJobExecutionProgressList(jobId int) ([]*models.JobExecutionProgress, error) {
	sqlStr := `SELECT id, job_id, projection_id, total_rows, pending_rows, loading_rows,
			  processing_rows, completed_rows, success_rows, failed_rows, created_at, updated_at
			  FROM job_execution_progress
			  WHERE job_id = ?
			  ORDER BY projection_id ASC`

	rows, err := m.dbConn.QueryRows(m.__connStr, sqlStr, jobId)
	if err != nil {
		klog.ErrorS(err, "GetJobExecutionProgressListFailed", "jobId", jobId)
		return nil, err
	}
	defer func(rows *ManagedRows) {
		_ = rows.Close()
	}(rows)

	progressList := make([]*models.JobExecutionProgress, 0)
	for rows.Next() {
		progress := models.JobExecutionProgress{}
		err = rows.Scan(&progress.Id, &progress.JobId, &progress.ProjectionId, &progress.TotalRows,
			&progress.PendingRows, &progress.LoadingRows, &progress.ProcessingRows,
			&progress.CompletedRows, &progress.SuccessRows, &progress.FailedRows,
			&progress.CreatedAt, &progress.UpdatedAt)
		if err != nil {
			klog.ErrorS(err, "ScanJobExecutionProgressFailed")
			continue
		}
		progressList = append(progressList, &progress)
	}

	return progressList, nil
}

// InitJobExecutionProgress Initialize job execution progress - MySQL version
func (m *MySQLDPilotDB) InitJobExecutionProgress(jobId int, projectionId int, totalRows int64) error {
	// MySQL uses INSERT ... ON DUPLICATE KEY UPDATE
	// First try to insert, do nothing if unique key conflicts (DO NOTHING implemented differently in MySQL)
	// Here we use INSERT IGNORE
	sqlStr := `INSERT IGNORE INTO job_execution_progress (job_id, projection_id, total_rows, pending_rows,
			  loading_rows, processing_rows, completed_rows, success_rows, failed_rows, created_at, updated_at)
			  VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())`

	return m.dbConn.ExecSql(m.__connStr, sqlStr, jobId, projectionId, totalRows, totalRows, 0, 0, 0, 0, 0)
}

// UpdateJobExecutionProgress Update job execution progress - MySQL version
func (m *MySQLDPilotDB) UpdateJobExecutionProgress(progress *models.JobExecutionProgress) error {
	// MySQL uses ON DUPLICATE KEY UPDATE
	sqlStr := `INSERT INTO job_execution_progress (job_id, projection_id, total_rows, pending_rows,
			  loading_rows, processing_rows, completed_rows, success_rows, failed_rows, created_at, updated_at)
			  VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())
			  ON DUPLICATE KEY UPDATE
			  total_rows = VALUES(total_rows),
			  pending_rows = VALUES(pending_rows),
			  loading_rows = VALUES(loading_rows),
			  processing_rows = VALUES(processing_rows),
			  completed_rows = VALUES(completed_rows),
			  success_rows = VALUES(success_rows),
			  failed_rows = VALUES(failed_rows),
			  updated_at = NOW()`

	err := m.dbConn.ExecSql(m.__connStr, sqlStr, progress.JobId, progress.ProjectionId, progress.TotalRows,
		progress.PendingRows, progress.LoadingRows, progress.ProcessingRows, progress.CompletedRows,
		progress.SuccessRows, progress.FailedRows)

	// Detect foreign key constraint error - if job already deleted, ignore this error
	if err != nil && isMySQLForeignKeyError(err, "job_execution_progress_ibfk") {
		klog.V(2).InfoS("UpdateJobExecutionProgress: job already deleted, ignoring progress update",
			"JobId", progress.JobId, "ProjectionId", progress.ProjectionId)
		return nil
	}

	return err
}

// isMySQLForeignKeyError Check if it's a foreign key constraint error
func isMySQLForeignKeyError(err error, constraintPrefix string) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	// MySQL foreign key constraint error usually contains "a foreign key constraint fails"
	return strings.Contains(errStr, "foreign key constraint fails") &&
		strings.Contains(errStr, constraintPrefix)
}

// Ensure all implementations satisfy interface
var _ DPilotDBInterface = (*PostgresDPilotDB)(nil)
var _ DPilotDBInterface = (*MySQLDPilotDB)(nil)