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

type PostgresDPilotDB struct {
	__connStr string
	dbConn    *DBConnection
}

func NewPostgresDPilotDB(config *configuration.EnvConfig) *PostgresDPilotDB {
	db := NewDBConnection(config)
	return &PostgresDPilotDB{
		__connStr: db.GetDPilotConn(),
		dbConn:    db,
	}
}

func (m *PostgresDPilotDB) QueryAllJobs() ([]*models.Job, error) {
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

func (m *PostgresDPilotDB) DeleteJobRelated(id string) error {
	sqls := []struct {
		query string
		args  []interface{}
	}{
		{"DELETE FROM job WHERE id=$1", []interface{}{id}},
		{"DELETE FROM execute_record WHERE job_id = $1", []interface{}{id}},
	}
	err := m.dbConn.ExecSqlInTransaction(m.__connStr, sqls)
	if err != nil {
		return err
	}
	return nil
}

// GetJobExecutionLastId - Execute Record
func (m *PostgresDPilotDB) GetJobExecutionLastId(jobId string) (int64, error) {
	sqlStr := `SELECT last_id FROM execute_record WHERE job_id = $1`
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

func (m *PostgresDPilotDB) AddOrUpdateJobExecutionLastId(jobId string, lastId int64) error {
	sqlStr := "INSERT INTO execute_record(job_id, last_id) VALUES ($1, $2) ON CONFLICT (job_id) DO UPDATE SET last_id = EXCLUDED.last_id"
	return m.dbConn.ExecSql(m.__connStr, sqlStr, jobId, lastId)
}

func (m *PostgresDPilotDB) IsFunctionExists(funcName string) bool {
	sqlStr := "SELECT name FROM dify_func WHERE name = $1 LIMIT 1"
	var name string
	err := m.dbConn.ScanRow(m.__connStr, sqlStr, []interface{}{&name}, funcName)
	return err == nil
}

// CreateFunction - Create a function, writes (funcName, appId) to dify_func table
func (m *PostgresDPilotDB) CreateFunction1(funcName string, appId string) error {
	sqlStr := "INSERT INTO dify_func(name, app_id) VALUES ($1, $2)"
	return m.dbConn.ExecSql(m.__connStr, sqlStr, funcName, appId)
}

func (m *PostgresDPilotDB) DropFunction(funcName string) error {
	sqlStr := "DELETE FROM dify_func WHERE name = $1"
	return m.dbConn.ExecSql(m.__connStr, sqlStr, funcName)
}

func (m *PostgresDPilotDB) QueryAllFunctions() ([]*pgmodels.DifyFuncEntity, error) {
	sqlStr := "SELECT name, app_id, created_time FROM dify_func ORDER BY created_time DESC"
	return m.doQueryFunctions(sqlStr)
}

func (m *PostgresDPilotDB) QueryFunctionsLike(pattern string) ([]*pgmodels.DifyFuncEntity, error) {
	sqlStr := "SELECT name, app_id, created_time FROM dify_func WHERE name LIKE $1 ORDER BY created_time DESC"
	return m.doQueryFunctions(sqlStr, pattern)
}

func (m *PostgresDPilotDB) doQueryFunctions(sqlStr string, args ...interface{}) ([]*pgmodels.DifyFuncEntity, error) {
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

// ValidateCredentials Validate user credentials
func (m *PostgresDPilotDB) ValidateCredentials(username, password string) (*pgmodels.User, error) {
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

// ///// Team methods

// GetAllTeams Get all teams
func (m *PostgresDPilotDB) GetAllTeams() ([]*pgmodels.Team, error) {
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
func (m *PostgresDPilotDB) GetTeamByName(name string) (*pgmodels.Team, error) {
	sqlStr := `SELECT id, name, title, created_at, updated_at
			  FROM teams WHERE name = $1`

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
func (m *PostgresDPilotDB) CreateTeam(team *pgmodels.Team) error {
	// Check if name already exists
	_, err := m.GetTeamByName(team.Name)
	if err == nil {
		return coreerrors.ErrTeamNameExists
	}

	sqlStr := `INSERT INTO teams (name, title) VALUES ($1, $2)`

	return m.dbConn.ExecSql(m.__connStr, sqlStr, team.Name, team.Title)
}

// UpdateTeam Update team
func (m *PostgresDPilotDB) UpdateTeam(name string, req *pgmodels.TeamUpdateRequest) error {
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
		query: `UPDATE teams SET title = $1, updated_at = CURRENT_TIMESTAMP WHERE name = $2`,
		args:  []interface{}{req.Title, name},
	})

	// If MemberIDs provided, add member update operations
	if req.MemberIDs != nil {
		// First delete all existing member relationships
		sqls = append(sqls, struct {
			query string
			args  []interface{}
		}{
			query: `DELETE FROM user_teams WHERE team_name = $1`,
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
				query: `INSERT INTO user_teams (user_id, team_name, team_role) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
				args:  []interface{}{userID, name, role},
			})
		}
	}

	// Execute transaction
	return m.dbConn.ExecSqlInTransaction(m.__connStr, sqls)
}

// DeleteTeam Delete team
func (m *PostgresDPilotDB) DeleteTeam(name string) error {
	sqlStr := `DELETE FROM teams WHERE name = $1`

	return m.dbConn.ExecSql(m.__connStr, sqlStr, name)
}

// IsTeamDeletable Check if team can be deleted
func (m *PostgresDPilotDB) IsTeamDeletable(name string) (bool, error) {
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
func (m *PostgresDPilotDB) CountUsersInTeam(name string) (int, error) {
	sqlStr := `SELECT COUNT(*) FROM user_teams WHERE team_name = $1`

	var count int
	err := m.dbConn.ScanRow(m.__connStr, sqlStr, []interface{}{&count}, name)
	if err != nil {
		return 0, err
	}

	return count, nil
}

// GetTeamMembers Get all member IDs of team
func (m *PostgresDPilotDB) GetTeamMembers(name string) ([]int, error) {
	sqlStr := `SELECT user_id FROM user_teams WHERE team_name = $1`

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
func (m *PostgresDPilotDB) GetUserTeams(userID int) ([]*pgmodels.Team, error) {
	sqlStr := `SELECT t.id, t.name, t.title, ut.team_role, t.created_at, t.updated_at
			  FROM teams t
			  JOIN user_teams ut ON t.name = ut.team_name
			  WHERE ut.user_id = $1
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
func (m *PostgresDPilotDB) AddUserToTeam(userID int, teamName string) error {
	return m.addUserToTeamWithRole(userID, teamName, pgmodels.TeamRoleMember)
}

func (m *PostgresDPilotDB) addUserToTeamWithRole(userID int, teamName, teamRole string) error {
	sqlStr := `INSERT INTO user_teams (user_id, team_name, team_role) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`

	return m.dbConn.ExecSql(m.__connStr, sqlStr, userID, teamName, teamRole)
}

func (m *PostgresDPilotDB) UpdateUserTeamRole(userID int, teamName, teamRole string) error {
	sqlStr := `UPDATE user_teams SET team_role = $1 WHERE user_id = $2 AND team_name = $3`
	return m.dbConn.ExecSql(m.__connStr, sqlStr, teamRole, userID, teamName)
}

// RemoveUserFromTeam Remove user from team
func (m *PostgresDPilotDB) RemoveUserFromTeam(userID int, teamName string) error {
	sqlStr := `DELETE FROM user_teams WHERE user_id = $1 AND team_name = $2`

	return m.dbConn.ExecSql(m.__connStr, sqlStr, userID, teamName)
}

// SetUserTeams Set all teams for user (removes old relationships, adds new ones)
func (m *PostgresDPilotDB) SetUserTeams(userID int, teamNames []string) error {
	existingRoles, err := m.getUserTeamRoles(userID)
	if err != nil {
		return err
	}

	// First remove all existing relationships
	sqlStr := `DELETE FROM user_teams WHERE user_id = $1`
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

func (m *PostgresDPilotDB) getUserTeamRoles(userID int) (map[string]string, error) {
	sqlStr := `SELECT team_name, team_role FROM user_teams WHERE user_id = $1`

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

func (m *PostgresDPilotDB) getTeamMemberRoles(teamName string) (map[int]string, error) {
	sqlStr := `SELECT user_id, team_role FROM user_teams WHERE team_name = $1`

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
func (m *PostgresDPilotDB) IsUserAdmin(userID int) (bool, error) {
	sqlStr := `SELECT COUNT(*) FROM users WHERE id = $1 AND role = $2`

	var count int
	err := m.dbConn.ScanRow(m.__connStr, sqlStr, []interface{}{&count}, userID, pgmodels.RoleSysAdmin)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

// ////// Users

// GetUserByUsername Get user by username
func (m *PostgresDPilotDB) GetUserByUsername(username string) (*pgmodels.User, error) {
	sqlStr := `SELECT id, username, password, role, email, must_change_password, created_at, updated_at
			  FROM users WHERE username = $1`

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
func (m *PostgresDPilotDB) GetUserByID(id int) (*pgmodels.User, error) {
	sqlStr := `SELECT id, username, password, role, email, must_change_password, created_at, updated_at
			  FROM users WHERE id = $1`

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
func (m *PostgresDPilotDB) GetAllUsers() ([]*pgmodels.User, error) {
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
func (m *PostgresDPilotDB) CreateUser(req *pgmodels.UserCreateRequest) error {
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
			  VALUES ($1, $2, $3, $4)`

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
func (m *PostgresDPilotDB) UpdateUser(id int, req *pgmodels.UserUpdateRequest) error {
	// Build dynamic update query
	var args []interface{}
	var setClauses []string
	argIndex := 1

	if req.Email != "" {
		setClauses = append(setClauses, fmt.Sprintf("email = $%d", argIndex))
		args = append(args, req.Email)
		argIndex++
	}

	if req.TeamNames != nil {
		// User teams will be updated via separate operation
	}

	if len(setClauses) > 0 {
		setClauses = append(setClauses, fmt.Sprintf("updated_at = CURRENT_TIMESTAMP"))
		sqlStr := fmt.Sprintf(`UPDATE users SET %s WHERE id = $%d`, strings.Join(setClauses, ", "), argIndex)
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
func (m *PostgresDPilotDB) DeleteUser(id int) error {
	// First remove all team relationships
	sqlStr := `DELETE FROM user_teams WHERE user_id = $1`
	err := m.dbConn.ExecSql(m.__connStr, sqlStr, id)
	if err != nil {
		return err
	}

	// Then delete the user
	sqlStr = `DELETE FROM users WHERE id = $1`
	return m.dbConn.ExecSql(m.__connStr, sqlStr, id)
}

// ChangePassword Change password
func (m *PostgresDPilotDB) ChangePassword(id int, oldPassword, newPassword string) error {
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
			  SET password = $1, must_change_password = CASE WHEN username = 'admin' THEN FALSE ELSE must_change_password END, updated_at = CURRENT_TIMESTAMP
			  WHERE id = $2`

	return m.dbConn.ExecSql(m.__connStr, sqlStr, hashedPassword, id)
}

// ResetPassword Reset password (admin operation)
func (m *PostgresDPilotDB) ResetPassword(id int, newPassword string) error {
	// Hash new password
	hashedPassword, err := jwtutils.HashPassword(newPassword)
	if err != nil {
		return err
	}

	sqlStr := `UPDATE users SET password = $1, updated_at = CURRENT_TIMESTAMP
			  WHERE id = $2`

	return m.dbConn.ExecSql(m.__connStr, sqlStr, hashedPassword, id)
}

func (m *PostgresDPilotDB) ShouldShowDefaultAdminHint() (bool, error) {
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

// ////// Service Config

// GetDifyConfig Get Dify configuration
func (m *PostgresDPilotDB) GetDifyConfig() (*pgmodels.DifyConfig, error) {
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
func (m *PostgresDPilotDB) SaveDifyConfig(config *pgmodels.DifyConfig) error {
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
				  platform_url = $1, db_datasource = $2, db_host = $3, db_port = $4,
				  db_user = $5, db_password = $6, updated_at = CURRENT_TIMESTAMP
				  WHERE id = $7`

		return m.dbConn.ExecSql(m.__connStr, sqlStr, config.PlatformURL, config.DBDatasource,
			config.DBHost, config.DBPort, config.DBUser, config.DBPassword,
			existing.ID)
	}

	// Insert new configuration
	sqlStr := `INSERT INTO dify_config (platform_url, db_datasource, db_host, db_port,
			  db_user, db_password) VALUES ($1, $2, $3, $4, $5, $6)`

	return m.dbConn.ExecSql(m.__connStr, sqlStr, config.PlatformURL, config.DBDatasource,
		config.DBHost, config.DBPort, config.DBUser, config.DBPassword)
}

// GetN8NConfig Get N8N configuration
func (m *PostgresDPilotDB) GetN8NConfig() (*pgmodels.N8NConfig, error) {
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
func (m *PostgresDPilotDB) SaveN8NConfig(config *pgmodels.N8NConfig) error {
	// Check if configuration already exists
	existing, err := m.GetN8NConfig()

	if err != nil && !errors.Is(err, coreerrors.ErrN8NConfigNotFound) {
		return err
	}

	if existing != nil {
		// Update existing configuration
		sqlStr := `UPDATE n8n_config SET
				  platform_url = $1, enabled = $2, updated_at = CURRENT_TIMESTAMP
				  WHERE id = $3`
		return m.dbConn.ExecSql(m.__connStr, sqlStr, config.PlatformURL, config.Enabled, existing.ID)
	}

	// Insert new configuration
	sqlStr := `INSERT INTO n8n_config (platform_url, enabled) VALUES ($1, $2)`
	return m.dbConn.ExecSql(m.__connStr, sqlStr, config.PlatformURL, config.Enabled)
}

// /////////// JOB

// GetAllJobs Get all job list (supports pagination and status filtering)
func (m *PostgresDPilotDB) GetAllJobs(page, pageSize int, status *int) ([]*pgmodels.Job, int, error) {
	offset := (page - 1) * pageSize

	// Build query conditions
	whereClause := ""
	args := []interface{}{}
	if status != nil {
		whereClause = " WHERE status = $1"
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
	`
	// Add pagination parameters
	if status != nil {
		sqlStr += ` LIMIT $2 OFFSET $3`
		args = append(args, pageSize, offset)
	} else {
		sqlStr += ` LIMIT $1 OFFSET $2`
		args = append(args, pageSize, offset)
	}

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
func (m *PostgresDPilotDB) GetJobsByTeamName(teamName string, page, pageSize int, status *int) ([]*pgmodels.Job, int, error) {
	offset := (page - 1) * pageSize

	// Build query conditions
	whereClause := " WHERE team_name = $1"
	args := []interface{}{teamName}
	argIndex := 2

	if status != nil {
		whereClause += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, *status)
		argIndex++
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
	`
	// Add pagination parameters
	sqlStr += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argIndex, argIndex+1)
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
func (m *PostgresDPilotDB) GetJobByID(id int) (*pgmodels.Job, error) {
	sqlStr := `
		SELECT id, title, content, created_by, created_at, updated_at, status, team_name
		FROM job
		WHERE id = $1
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
func (m *PostgresDPilotDB) CreateJob(j *pgmodels.Job) error {
	sqlStr := `
		INSERT INTO job (title, content, created_by, created_at, updated_at, status, team_name)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`

	now := time.Now()
	err := m.dbConn.ScanRow(m.__connStr, sqlStr,
		[]interface{}{&j.ID},
		j.Title, j.Content, j.CreatedBy, now, now, j.Status, j.TeamName)
	if err != nil {
		klog.ErrorS(err, "CreateJobFailed")
		return err
	}

	j.CreatedAt = now
	j.UpdatedAt = now
	return nil
}

// UpdateJob Update job
func (m *PostgresDPilotDB) UpdateJob(j *pgmodels.Job) error {
	sqlStr := `
		UPDATE job
		SET title = $1, content = $2, updated_at = $3
		WHERE id = $4
	`

	j.UpdatedAt = time.Now()
	return m.dbConn.ExecSql(m.__connStr, sqlStr, j.Title, j.Content, j.UpdatedAt, j.ID)
}

// UpdateJobStatus Update job status
func (m *PostgresDPilotDB) UpdateJobStatus(id int, status int) error {
	sqlStr := `
		UPDATE job
		SET status = $1, updated_at = $2
		WHERE id = $3
	`

	return m.dbConn.ExecSql(m.__connStr, sqlStr, status, time.Now(), id)
}

// DeleteJob Delete job
func (m *PostgresDPilotDB) DeleteJob(id int) error {
	// First check job status
	job, err := m.GetJobByID(id)
	if err != nil {
		return err
	}

	if job.Status == 1 {
		return coreerrors.ErrJobRunningCannotDelete
	}

	sqlStr := `DELETE FROM job WHERE id = $1`
	return m.dbConn.ExecSql(m.__connStr, sqlStr, id)
}

// BatchDeleteJobs Batch delete jobs
func (m *PostgresDPilotDB) BatchDeleteJobs(ids []int) (int, []map[string]interface{}, error) {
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
		sqlStr := `DELETE FROM job WHERE id = $1`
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
func (m *PostgresDPilotDB) GetJobExecutionProgress(jobId int, projectionId int) (*models.JobExecutionProgress, error) {
	sqlStr := `SELECT id, job_id, projection_id, total_rows, pending_rows, loading_rows,
			  processing_rows, completed_rows, success_rows, failed_rows, created_at, updated_at
			  FROM job_execution_progress
			  WHERE job_id = $1 AND projection_id = $2`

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
func (m *PostgresDPilotDB) GetJobExecutionProgressList(jobId int) ([]*models.JobExecutionProgress, error) {
	sqlStr := `SELECT id, job_id, projection_id, total_rows, pending_rows, loading_rows,
			  processing_rows, completed_rows, success_rows, failed_rows, created_at, updated_at
			  FROM job_execution_progress
			  WHERE job_id = $1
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

// InitJobExecutionProgress Initialize job execution progress
func (m *PostgresDPilotDB) InitJobExecutionProgress(jobId int, projectionId int, totalRows int64) error {
	sqlStr := `INSERT INTO job_execution_progress (job_id, projection_id, total_rows, pending_rows,
			  loading_rows, processing_rows, completed_rows, success_rows, failed_rows, created_at, updated_at)
			  VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			  ON CONFLICT (job_id, projection_id) DO NOTHING`

	return m.dbConn.ExecSql(m.__connStr, sqlStr, jobId, projectionId, totalRows, totalRows, 0, 0, 0, 0, 0)
}

// UpdateJobExecutionProgress Update job execution progress
func (m *PostgresDPilotDB) UpdateJobExecutionProgress(progress *models.JobExecutionProgress) error {
	sqlStr := `INSERT INTO job_execution_progress (job_id, projection_id, total_rows, pending_rows,
			  loading_rows, processing_rows, completed_rows, success_rows, failed_rows, created_at, updated_at)
			  VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			  ON CONFLICT (job_id, projection_id) DO UPDATE SET
			  total_rows = EXCLUDED.total_rows,
			  pending_rows = EXCLUDED.pending_rows,
			  loading_rows = EXCLUDED.loading_rows,
			  processing_rows = EXCLUDED.processing_rows,
			  completed_rows = EXCLUDED.completed_rows,
			  success_rows = EXCLUDED.success_rows,
			  failed_rows = EXCLUDED.failed_rows,
			  updated_at = CURRENT_TIMESTAMP`

	err := m.dbConn.ExecSql(m.__connStr, sqlStr, progress.JobId, progress.ProjectionId, progress.TotalRows,
		progress.PendingRows, progress.LoadingRows, progress.ProcessingRows, progress.CompletedRows,
		progress.SuccessRows, progress.FailedRows)

	// Detect foreign key constraint error - if job already deleted, ignore this error
	if err != nil && isPostgresForeignKeyError(err, "job_execution_progress_job_id_fkey") {
		klog.V(2).InfoS("UpdateJobExecutionProgress: job already deleted, ignoring progress update",
			"JobId", progress.JobId, "ProjectionId", progress.ProjectionId)
		return nil
	}

	return err
}

// isPostgresForeignKeyError Check if it's the specified foreign key constraint error
func isPostgresForeignKeyError(err error, constraintName string) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	return strings.Contains(errStr, "violates foreign key constraint") &&
		strings.Contains(errStr, constraintName)
}

// Ensure Postgres implementation satisfies interface
var _ DPilotDBInterface = (*PostgresDPilotDB)(nil)