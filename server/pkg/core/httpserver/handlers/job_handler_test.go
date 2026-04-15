package handlers

import (
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sohu-mptc/dpilot/server/cmd/dpilot/app/configuration"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb/pgmodels"
)

func TestJobHandler_GetJobs_ReturnsOnlyCurrentTeamJobsForNonAdmin(t *testing.T) {
	handler := newTestJobHandler(t)

	mustCreateTeam(t, handler.dpilotDB, "team_a", "Team A")
	mustCreateTeam(t, handler.dpilotDB, "team_b", "Team B")
	mustCreateUser(t, handler.dpilotDB, "dev_team_a", []string{"team_a"})

	user, err := handler.dpilotDB.GetUserByUsername("dev_team_a")
	if err != nil {
		t.Fatalf("load user failed: %v", err)
	}

	mustCreateJobRecord(t, handler.dpilotDB, "job-a", "team_a")
	mustCreateJobRecord(t, handler.dpilotDB, "job-b", "team_b")

	recorder := performRequestWithUserContext(t, http.MethodGet, handler.GetJobs, nil, map[string]string{
		"X-Current-Team": "team_a",
	}, user.ID, false, pgmodels.RoleUser)

	assertStatusCode(t, recorder, http.StatusOK)
	body := recorder.Body.String()
	assertBodyContains(t, body, "\"title\":\"job-a\"")
	if strings.Contains(body, "\"title\":\"job-b\"") {
		t.Fatalf("expected team_b job to be hidden, got %s", body)
	}
}

func TestJobHandler_GetJobs_RejectsMissingCurrentTeamForNonAdmin(t *testing.T) {
	handler := newTestJobHandler(t)

	mustCreateTeam(t, handler.dpilotDB, "team_a", "Team A")
	mustCreateUser(t, handler.dpilotDB, "dev_team_a", []string{"team_a"})

	user, err := handler.dpilotDB.GetUserByUsername("dev_team_a")
	if err != nil {
		t.Fatalf("load user failed: %v", err)
	}

	recorder := performRequestWithUserContext(t, http.MethodGet, handler.GetJobs, nil, nil, user.ID, false, pgmodels.RoleUser)

	assertStatusCode(t, recorder, http.StatusBadRequest)
	assertErrorCode(t, recorder, "common.current_team_required")
}

func TestJobHandler_GetJobs_RejectsCurrentTeamOutsideMembership(t *testing.T) {
	handler := newTestJobHandler(t)

	mustCreateTeam(t, handler.dpilotDB, "team_a", "Team A")
	mustCreateTeam(t, handler.dpilotDB, "team_b", "Team B")
	mustCreateUser(t, handler.dpilotDB, "dev_team_a", []string{"team_a"})

	user, err := handler.dpilotDB.GetUserByUsername("dev_team_a")
	if err != nil {
		t.Fatalf("load user failed: %v", err)
	}

	recorder := performRequestWithUserContext(t, http.MethodGet, handler.GetJobs, nil, map[string]string{
		"X-Current-Team": "team_b",
	}, user.ID, false, pgmodels.RoleUser)

	assertStatusCode(t, recorder, http.StatusForbidden)
	assertErrorCode(t, recorder, "common.current_team_forbidden")
}

func TestJobHandler_GetJobs_ReturnsAllJobsForSysAdmin(t *testing.T) {
	handler := newTestJobHandler(t)

	mustCreateTeam(t, handler.dpilotDB, "team_a", "Team A")
	mustCreateTeam(t, handler.dpilotDB, "team_b", "Team B")
	mustCreateJobRecord(t, handler.dpilotDB, "job-a", "team_a")
	mustCreateJobRecord(t, handler.dpilotDB, "job-b", "team_b")

	admin, err := handler.dpilotDB.GetUserByUsername("admin")
	if err != nil {
		t.Fatalf("load admin failed: %v", err)
	}

	recorder := performRequestWithUserContext(t, http.MethodGet, handler.GetJobs, nil, map[string]string{
		"X-Current-Team": pgmodels.DefaultAdminTeamName,
	}, admin.ID, true, pgmodels.RoleSysAdmin)

	assertStatusCode(t, recorder, http.StatusOK)
	body := recorder.Body.String()
	assertBodyContains(t, body, "\"title\":\"job-a\"")
	assertBodyContains(t, body, "\"title\":\"job-b\"")
}

func TestJobHandler_DeleteJob_RejectsCrossTeamJobForNonAdmin(t *testing.T) {
	handler := newTestJobHandler(t)

	mustCreateTeam(t, handler.dpilotDB, "team_a", "Team A")
	mustCreateTeam(t, handler.dpilotDB, "team_b", "Team B")
	mustCreateUser(t, handler.dpilotDB, "dev_team_a", []string{"team_a"})

	user, err := handler.dpilotDB.GetUserByUsername("dev_team_a")
	if err != nil {
		t.Fatalf("load user failed: %v", err)
	}

	jobID := mustCreateJobRecord(t, handler.dpilotDB, "job-b", "team_b")

	recorder := performRequestWithUserContext(t, http.MethodDelete, handler.DeleteJob, nil, map[string]string{
		"X-Current-Team": "team_a",
	}, user.ID, false, pgmodels.RoleUser, strconv.Itoa(jobID))

	assertStatusCode(t, recorder, http.StatusForbidden)
	assertErrorCode(t, recorder, "common.cross_team.job.delete_forbidden")
}

func newTestJobHandler(t *testing.T) *JobHandler {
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

	return NewJobHandler(dpilotdb.NewDPilotDB(config))
}

func mustCreateTeam(t *testing.T, db *dpilotdb.DPilotDB, name, title string) {
	t.Helper()
	if err := db.CreateTeam(&pgmodels.Team{Name: name, Title: title}); err != nil {
		t.Fatalf("create team %s failed: %v", name, err)
	}
}

func mustCreateUser(t *testing.T, db *dpilotdb.DPilotDB, username string, teamNames []string) {
	t.Helper()
	if err := db.CreateUser(&pgmodels.UserCreateRequest{
		Username:  username,
		Password:  "secret123",
		TeamNames: teamNames,
	}); err != nil {
		t.Fatalf("create user %s failed: %v", username, err)
	}
}

func mustCreateJobRecord(t *testing.T, db *dpilotdb.DPilotDB, title, teamName string) int {
	t.Helper()

	job := &pgmodels.Job{
		Title:     title,
		Content:   "test-content",
		CreatedBy: "tester",
		Status:    0,
		TeamName:  teamName,
	}

	if err := db.CreateJob(job); err != nil {
		t.Fatalf("create job %s failed: %v", title, err)
	}

	return job.ID
}
