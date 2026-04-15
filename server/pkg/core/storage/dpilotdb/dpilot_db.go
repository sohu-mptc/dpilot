package dpilotdb

import (
	"github.com/sohu-mptc/dpilot/server/cmd/dpilot/app/configuration"
	"github.com/sohu-mptc/dpilot/server/pkg/core/models"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb/pgmodels"
)

type DPilotDB struct {
	impl DPilotDBInterface
}

func NewDPilotDB(config *configuration.EnvConfig) *DPilotDB {
	dbType := config.DpilotDB.Type
	if dbType == "" {
		dbType = DBTypeSQLite
	}

	var impl DPilotDBInterface
	switch dbType {
	case DBTypeMySQL:
		impl = NewMySQLDPilotDB(config)
	case DBTypePostgres:
		impl = NewPostgresDPilotDB(config)
	case DBTypeSQLite:
		fallthrough
	default:
		impl = NewSQLiteDPilotDB(config)
	}

	return &DPilotDB{
		impl: impl,
	}
}

func (m *DPilotDB) QueryAllJobs() ([]*models.Job, error) {
	return m.impl.QueryAllJobs()
}

func (m *DPilotDB) DeleteJobRelated(id string) error {
	return m.impl.DeleteJobRelated(id)
}

func (m *DPilotDB) GetJobExecutionLastId(jobId string) (int64, error) {
	return m.impl.GetJobExecutionLastId(jobId)
}

func (m *DPilotDB) AddOrUpdateJobExecutionLastId(jobId string, lastId int64) error {
	return m.impl.AddOrUpdateJobExecutionLastId(jobId, lastId)
}

func (m *DPilotDB) IsFunctionExists(funcName string) bool {
	return m.impl.IsFunctionExists(funcName)
}

func (m *DPilotDB) CreateFunction1(funcName string, appId string) error {
	return m.impl.CreateFunction1(funcName, appId)
}

func (m *DPilotDB) DropFunction(funcName string) error {
	return m.impl.DropFunction(funcName)
}

func (m *DPilotDB) QueryAllFunctions() ([]*pgmodels.DifyFuncEntity, error) {
	return m.impl.QueryAllFunctions()
}

func (m *DPilotDB) QueryFunctionsLike(pattern string) ([]*pgmodels.DifyFuncEntity, error) {
	return m.impl.QueryFunctionsLike(pattern)
}

func (m *DPilotDB) GetUserByUsername(username string) (*pgmodels.User, error) {
	return m.impl.GetUserByUsername(username)
}

func (m *DPilotDB) GetUserByID(id int) (*pgmodels.User, error) {
	return m.impl.GetUserByID(id)
}

func (m *DPilotDB) GetAllUsers() ([]*pgmodels.User, error) {
	return m.impl.GetAllUsers()
}

func (m *DPilotDB) CreateUser(req *pgmodels.UserCreateRequest) error {
	return m.impl.CreateUser(req)
}

func (m *DPilotDB) UpdateUser(id int, req *pgmodels.UserUpdateRequest) error {
	return m.impl.UpdateUser(id, req)
}

func (m *DPilotDB) DeleteUser(id int) error {
	return m.impl.DeleteUser(id)
}

func (m *DPilotDB) ChangePassword(id int, oldPassword, newPassword string) error {
	return m.impl.ChangePassword(id, oldPassword, newPassword)
}

func (m *DPilotDB) ResetPassword(id int, newPassword string) error {
	return m.impl.ResetPassword(id, newPassword)
}

func (m *DPilotDB) ValidateCredentials(username, password string) (*pgmodels.User, error) {
	return m.impl.ValidateCredentials(username, password)
}

func (m *DPilotDB) ShouldShowDefaultAdminHint() (bool, error) {
	return m.impl.ShouldShowDefaultAdminHint()
}

func (m *DPilotDB) GetDifyConfig() (*pgmodels.DifyConfig, error) {
	return m.impl.GetDifyConfig()
}

func (m *DPilotDB) SaveDifyConfig(config *pgmodels.DifyConfig) error {
	return m.impl.SaveDifyConfig(config)
}

func (m *DPilotDB) GetN8NConfig() (*pgmodels.N8NConfig, error) {
	return m.impl.GetN8NConfig()
}

func (m *DPilotDB) SaveN8NConfig(config *pgmodels.N8NConfig) error {
	return m.impl.SaveN8NConfig(config)
}

func (m *DPilotDB) GetAllJobs(page, pageSize int, status *int) ([]*pgmodels.Job, int, error) {
	return m.impl.GetAllJobs(page, pageSize, status)
}

func (m *DPilotDB) GetJobsByTeamName(teamName string, page, pageSize int, status *int) ([]*pgmodels.Job, int, error) {
	return m.impl.GetJobsByTeamName(teamName, page, pageSize, status)
}

func (m *DPilotDB) GetJobByID(id int) (*pgmodels.Job, error) {
	return m.impl.GetJobByID(id)
}

func (m *DPilotDB) CreateJob(j *pgmodels.Job) error {
	return m.impl.CreateJob(j)
}

func (m *DPilotDB) UpdateJob(j *pgmodels.Job) error {
	return m.impl.UpdateJob(j)
}

func (m *DPilotDB) UpdateJobStatus(id int, status int) error {
	return m.impl.UpdateJobStatus(id, status)
}

func (m *DPilotDB) DeleteJob(id int) error {
	return m.impl.DeleteJob(id)
}

func (m *DPilotDB) BatchDeleteJobs(ids []int) (int, []map[string]interface{}, error) {
	return m.impl.BatchDeleteJobs(ids)
}

func (m *DPilotDB) GetJobExecutionProgress(jobId int, projectionId int) (*models.JobExecutionProgress, error) {
	return m.impl.GetJobExecutionProgress(jobId, projectionId)
}

func (m *DPilotDB) GetJobExecutionProgressList(jobId int) ([]*models.JobExecutionProgress, error) {
	return m.impl.GetJobExecutionProgressList(jobId)
}

func (m *DPilotDB) InitJobExecutionProgress(jobId int, projectionId int, totalRows int64) error {
	return m.impl.InitJobExecutionProgress(jobId, projectionId, totalRows)
}

func (m *DPilotDB) UpdateJobExecutionProgress(progress *models.JobExecutionProgress) error {
	return m.impl.UpdateJobExecutionProgress(progress)
}

// Team management methods
func (m *DPilotDB) GetAllTeams() ([]*pgmodels.Team, error) {
	return m.impl.GetAllTeams()
}

func (m *DPilotDB) GetTeamByName(name string) (*pgmodels.Team, error) {
	return m.impl.GetTeamByName(name)
}

func (m *DPilotDB) CreateTeam(team *pgmodels.Team) error {
	return m.impl.CreateTeam(team)
}

func (m *DPilotDB) UpdateTeam(name string, req *pgmodels.TeamUpdateRequest) error {
	return m.impl.UpdateTeam(name, req)
}

func (m *DPilotDB) DeleteTeam(name string) error {
	return m.impl.DeleteTeam(name)
}

func (m *DPilotDB) IsTeamDeletable(name string) (bool, error) {
	return m.impl.IsTeamDeletable(name)
}

func (m *DPilotDB) CountUsersInTeam(name string) (int, error) {
	return m.impl.CountUsersInTeam(name)
}

func (m *DPilotDB) GetTeamMembers(name string) ([]int, error) {
	return m.impl.GetTeamMembers(name)
}

// User-Team relationship methods
func (m *DPilotDB) GetUserTeams(userID int) ([]*pgmodels.Team, error) {
	return m.impl.GetUserTeams(userID)
}

func (m *DPilotDB) AddUserToTeam(userID int, teamName string) error {
	return m.impl.AddUserToTeam(userID, teamName)
}

func (m *DPilotDB) UpdateUserTeamRole(userID int, teamName, teamRole string) error {
	return m.impl.UpdateUserTeamRole(userID, teamName, teamRole)
}

func (m *DPilotDB) RemoveUserFromTeam(userID int, teamName string) error {
	return m.impl.RemoveUserFromTeam(userID, teamName)
}

func (m *DPilotDB) SetUserTeams(userID int, teamNames []string) error {
	return m.impl.SetUserTeams(userID, teamNames)
}

func (m *DPilotDB) IsUserAdmin(userID int) (bool, error) {
	return m.impl.IsUserAdmin(userID)
}
