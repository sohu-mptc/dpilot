package handlers

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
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

func TestUserHandler_CreateUser_UsesRequestedTeamsEvenWithCurrentTeamHeader(t *testing.T) {
	handler := newTestUserHandler(t)

	err := handler.dpilotDB.CreateTeam(&pgmodels.Team{
		Name:  "team_a",
		Title: "Team A",
	})
	if err != nil {
		t.Fatalf("seed team failed: %v", err)
	}

	recorder := performJSONRequestWithHeaders(t, handler.CreateUser, map[string]any{
		"username":   "alice",
		"password":   "secret123",
		"team_names": []string{"team_a"},
	}, map[string]string{
		"X-Current-Team": pgmodels.DefaultAdminTeamName,
	})

	assertStatusCode(t, recorder, http.StatusCreated)

	user, err := handler.dpilotDB.GetUserByUsername("alice")
	if err != nil {
		t.Fatalf("expected created user, got error: %v", err)
	}
	if len(user.Teams) != 1 || user.Teams[0].Name != "team_a" {
		t.Fatalf("expected user teams to be [team_a], got %+v", user.Teams)
	}
}

func TestUserHandler_CreateUser_CanCreateTeamAdminMemberships(t *testing.T) {
	handler := newTestUserHandler(t)

	err := handler.dpilotDB.CreateTeam(&pgmodels.Team{
		Name:  "team_a",
		Title: "Team A",
	})
	if err != nil {
		t.Fatalf("seed team failed: %v", err)
	}

	recorder := performJSONRequestWithHeaders(t, handler.CreateUser, map[string]any{
		"username":      "team_admin_u1",
		"password":      "secret123",
		"team_names":    []string{"team_a"},
		"is_team_admin": true,
	}, map[string]string{
		"X-Current-Team": pgmodels.DefaultAdminTeamName,
	})

	assertStatusCode(t, recorder, http.StatusCreated)

	user, err := handler.dpilotDB.GetUserByUsername("team_admin_u1")
	if err != nil {
		t.Fatalf("expected created user, got error: %v", err)
	}
	if len(user.Teams) != 1 || user.Teams[0].Name != "team_a" {
		t.Fatalf("expected user teams to be [team_a], got %+v", user.Teams)
	}
	if user.Teams[0].TeamRole != pgmodels.TeamRoleAdmin {
		t.Fatalf("expected created membership role %q, got %+v", pgmodels.TeamRoleAdmin, user.Teams[0])
	}
}

func TestUserHandler_GetAllUsers_RejectsCrossTeamAccessForNonAdmin(t *testing.T) {
	handler := newTestUserHandler(t)

	if err := handler.dpilotDB.CreateTeam(&pgmodels.Team{Name: "team_a", Title: "Team A"}); err != nil {
		t.Fatalf("seed team_a failed: %v", err)
	}

	if err := handler.dpilotDB.CreateUser(&pgmodels.UserCreateRequest{
		Username:  "dev_u1",
		Password:  "secret123",
		TeamNames: []string{"team_a"},
	}); err != nil {
		t.Fatalf("create dev_u1 failed: %v", err)
	}

	devUser, err := handler.dpilotDB.GetUserByUsername("dev_u1")
	if err != nil {
		t.Fatalf("load dev_u1 failed: %v", err)
	}

	recorder := performRequestWithUserContext(t, http.MethodGet, handler.GetAllUsers, nil, map[string]string{
		"X-Current-Team": pgmodels.DefaultAdminTeamName,
	}, devUser.ID, false, pgmodels.RoleUser)

	assertStatusCode(t, recorder, http.StatusForbidden)
	assertBodyContains(t, recorder.Body.String(), "需要Team management员权限")
}

func TestUserHandler_GetAllUsers_ReturnsCurrentTeamUsersForTeamAdmin(t *testing.T) {
	handler := newTestUserHandler(t)

	if err := handler.dpilotDB.CreateTeam(&pgmodels.Team{Name: "team_a", Title: "Team A"}); err != nil {
		t.Fatalf("seed team_a failed: %v", err)
	}

	if err := handler.dpilotDB.CreateUser(&pgmodels.UserCreateRequest{
		Username:  "dev_u1",
		Password:  "secret123",
		TeamNames: []string{"team_a"},
	}); err != nil {
		t.Fatalf("create dev_u1 failed: %v", err)
	}

	if err := handler.dpilotDB.CreateUser(&pgmodels.UserCreateRequest{
		Username:  "team_a_u2",
		Password:  "secret123",
		TeamNames: []string{"team_a"},
	}); err != nil {
		t.Fatalf("create team_a_u2 failed: %v", err)
	}

	devUser, err := handler.dpilotDB.GetUserByUsername("dev_u1")
	if err != nil {
		t.Fatalf("load dev_u1 failed: %v", err)
	}
	promoteUserToTeamAdmin(t, "dpilot.db", devUser.ID, "team_a")

	recorder := performRequestWithUserContext(t, http.MethodGet, handler.GetAllUsers, nil, map[string]string{
		"X-Current-Team": "team_a",
	}, devUser.ID, false, pgmodels.RoleUser)

	assertStatusCode(t, recorder, http.StatusOK)
	body := recorder.Body.String()
	if strings.Contains(body, "\"username\":\"admin\"") {
		t.Fatalf("expected non-admin list to exclude admin user, got %s", body)
	}
	assertBodyContains(t, body, "\"username\":\"dev_u1\"")
	assertBodyContains(t, body, "\"username\":\"team_a_u2\"")
}

func TestUserHandler_GetInviteCandidates_ReturnsUsersOutsideCurrentTeamForTeamAdmin(t *testing.T) {
	handler := newTestUserHandler(t)

	if err := handler.dpilotDB.CreateTeam(&pgmodels.Team{Name: "team_a", Title: "Team A"}); err != nil {
		t.Fatalf("seed team_a failed: %v", err)
	}
	if err := handler.dpilotDB.CreateTeam(&pgmodels.Team{Name: "team_b", Title: "Team B"}); err != nil {
		t.Fatalf("seed team_b failed: %v", err)
	}

	if err := handler.dpilotDB.CreateUser(&pgmodels.UserCreateRequest{
		Username:  "team_admin_u1",
		Password:  "secret123",
		TeamNames: []string{"team_a"},
	}); err != nil {
		t.Fatalf("create team_admin_u1 failed: %v", err)
	}
	if err := handler.dpilotDB.CreateUser(&pgmodels.UserCreateRequest{
		Username:  "same_team_u2",
		Password:  "secret123",
		TeamNames: []string{"team_a"},
	}); err != nil {
		t.Fatalf("create same_team_u2 failed: %v", err)
	}
	if err := handler.dpilotDB.CreateUser(&pgmodels.UserCreateRequest{
		Username:  "other_team_u3",
		Password:  "secret123",
		TeamNames: []string{"team_b"},
	}); err != nil {
		t.Fatalf("create other_team_u3 failed: %v", err)
	}

	teamAdmin, err := handler.dpilotDB.GetUserByUsername("team_admin_u1")
	if err != nil {
		t.Fatalf("load team_admin_u1 failed: %v", err)
	}
	promoteUserToTeamAdmin(t, "dpilot.db", teamAdmin.ID, "team_a")

	recorder := performRequestWithUserContext(t, http.MethodGet, handler.GetInviteCandidates, nil, map[string]string{
		"X-Current-Team": "team_a",
	}, teamAdmin.ID, false, pgmodels.RoleUser)

	assertStatusCode(t, recorder, http.StatusOK)
	body := recorder.Body.String()
	assertBodyContains(t, body, "\"username\":\"other_team_u3\"")
	if strings.Contains(body, "\"username\":\"same_team_u2\"") {
		t.Fatalf("expected current team users to be excluded, got %s", body)
	}
	if strings.Contains(body, "\"username\":\"team_admin_u1\"") {
		t.Fatalf("expected requester in current team to be excluded, got %s", body)
	}
}

func TestUserHandler_DeleteUser_WithCurrentTeamOnlyRemovesMembership(t *testing.T) {
	handler := newTestUserHandler(t)

	if err := handler.dpilotDB.CreateTeam(&pgmodels.Team{Name: "team_a", Title: "Team A"}); err != nil {
		t.Fatalf("seed team_a failed: %v", err)
	}
	if err := handler.dpilotDB.CreateTeam(&pgmodels.Team{Name: "team_b", Title: "Team B"}); err != nil {
		t.Fatalf("seed team_b failed: %v", err)
	}

	if err := handler.dpilotDB.CreateUser(&pgmodels.UserCreateRequest{
		Username:  "dev_admin",
		Password:  "secret123",
		TeamNames: []string{"team_a"},
	}); err != nil {
		t.Fatalf("create dev_admin failed: %v", err)
	}
	if err := handler.dpilotDB.CreateUser(&pgmodels.UserCreateRequest{
		Username:  "target_user",
		Password:  "secret123",
		TeamNames: []string{"team_a", "team_b"},
	}); err != nil {
		t.Fatalf("create target_user failed: %v", err)
	}

	devAdmin, err := handler.dpilotDB.GetUserByUsername("dev_admin")
	if err != nil {
		t.Fatalf("load dev_admin failed: %v", err)
	}
	targetUser, err := handler.dpilotDB.GetUserByUsername("target_user")
	if err != nil {
		t.Fatalf("load target_user failed: %v", err)
	}
	promoteUserToTeamAdmin(t, "dpilot.db", devAdmin.ID, "team_a")

	recorder := performRequestWithUserContext(t, http.MethodDelete, handler.DeleteUser, nil, map[string]string{
		"X-Current-Team": "team_a",
	}, devAdmin.ID, false, pgmodels.RoleUser, strconv.Itoa(targetUser.ID))

	assertStatusCode(t, recorder, http.StatusOK)
	assertBodyContains(t, recorder.Body.String(), "已从当前团队移除用户")

	reloadedUser, err := handler.dpilotDB.GetUserByUsername("target_user")
	if err != nil {
		t.Fatalf("target user should still exist: %v", err)
	}
	if userBelongsToTeam(reloadedUser, "team_a") {
		t.Fatalf("expected target user to be removed from team_a")
	}
	if !userBelongsToTeam(reloadedUser, "team_b") {
		t.Fatalf("expected target user to remain in team_b")
	}
}

func TestUserHandler_UpdateUser_WithCurrentTeamCanPromoteAndDemoteTeamAdmin(t *testing.T) {
	handler := newTestUserHandler(t)

	if err := handler.dpilotDB.CreateTeam(&pgmodels.Team{Name: "team_a", Title: "Team A"}); err != nil {
		t.Fatalf("seed team_a failed: %v", err)
	}

	if err := handler.dpilotDB.CreateUser(&pgmodels.UserCreateRequest{
		Username:  "team_admin_u1",
		Password:  "secret123",
		TeamNames: []string{"team_a"},
	}); err != nil {
		t.Fatalf("create team_admin_u1 failed: %v", err)
	}
	if err := handler.dpilotDB.CreateUser(&pgmodels.UserCreateRequest{
		Username:  "target_user",
		Password:  "secret123",
		TeamNames: []string{"team_a"},
	}); err != nil {
		t.Fatalf("create target_user failed: %v", err)
	}

	teamAdmin, err := handler.dpilotDB.GetUserByUsername("team_admin_u1")
	if err != nil {
		t.Fatalf("load team_admin_u1 failed: %v", err)
	}
	targetUser, err := handler.dpilotDB.GetUserByUsername("target_user")
	if err != nil {
		t.Fatalf("load target_user failed: %v", err)
	}
	promoteUserToTeamAdmin(t, "dpilot.db", teamAdmin.ID, "team_a")

	recorder := performJSONRequestWithUserContext(t, http.MethodPut, handler.UpdateUser, map[string]any{
		"is_current_team_admin": true,
	}, map[string]string{
		"X-Current-Team": "team_a",
	}, teamAdmin.ID, false, pgmodels.RoleUser, strconv.Itoa(targetUser.ID))
	assertStatusCode(t, recorder, http.StatusOK)

	reloadedUser, err := handler.dpilotDB.GetUserByUsername("target_user")
	if err != nil {
		t.Fatalf("reload target_user failed: %v", err)
	}
	updatedTeam := getUserTeam(reloadedUser, "team_a")
	if updatedTeam == nil || updatedTeam.TeamRole != pgmodels.TeamRoleAdmin {
		t.Fatalf("expected target_user to become team_admin, got %+v", reloadedUser.Teams)
	}

	recorder = performJSONRequestWithUserContext(t, http.MethodPut, handler.UpdateUser, map[string]any{
		"is_current_team_admin": false,
	}, map[string]string{
		"X-Current-Team": "team_a",
	}, teamAdmin.ID, false, pgmodels.RoleUser, strconv.Itoa(targetUser.ID))
	assertStatusCode(t, recorder, http.StatusOK)

	reloadedUser, err = handler.dpilotDB.GetUserByUsername("target_user")
	if err != nil {
		t.Fatalf("reload target_user failed: %v", err)
	}
	updatedTeam = getUserTeam(reloadedUser, "team_a")
	if updatedTeam == nil || updatedTeam.TeamRole != pgmodels.TeamRoleMember {
		t.Fatalf("expected target_user to become team_member, got %+v", reloadedUser.Teams)
	}
}

func newTestUserHandler(t *testing.T) *UserHandler {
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
	config.Jwt.Secret = "test-secret"
	config.Jwt.ExpireHours = 1

	return NewUserHandler(dpilotdb.NewDPilotDB(config), config)
}

func performJSONRequestWithHeaders(t *testing.T, handlerFunc gin.HandlerFunc, payload map[string]any, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()

	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload failed: %v", err)
	}

	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	req, err := http.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("create request failed: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	context.Request = req

	handlerFunc(context)
	return recorder
}

func performRequestWithUserContext(t *testing.T, method string, handlerFunc gin.HandlerFunc, payload map[string]any, headers map[string]string, userID int, isAdmin bool, role string, pathParams ...string) *httptest.ResponseRecorder {
	t.Helper()

	var bodyReader *bytes.Reader
	if payload != nil {
		body, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal payload failed: %v", err)
		}
		bodyReader = bytes.NewReader(body)
	} else {
		bodyReader = bytes.NewReader(nil)
	}

	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	requestPath := "/"
	if len(pathParams) > 0 {
		requestPath = "/" + pathParams[0]
	}
	req, err := http.NewRequest(method, requestPath, bodyReader)
	if err != nil {
		t.Fatalf("create request failed: %v", err)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	context.Request = req
	if len(pathParams) > 0 {
		context.Params = gin.Params{{Key: "id", Value: pathParams[0]}}
	}
	context.Set("user_id", userID)
	context.Set("is_admin", isAdmin)
	context.Set("role", role)

	handlerFunc(context)
	return recorder
}

func performJSONRequestWithUserContext(t *testing.T, method string, handlerFunc gin.HandlerFunc, payload map[string]any, headers map[string]string, userID int, isAdmin bool, role string, pathParams ...string) *httptest.ResponseRecorder {
	t.Helper()
	return performRequestWithUserContext(t, method, handlerFunc, payload, headers, userID, isAdmin, role, pathParams...)
}

func promoteUserToTeamAdmin(t *testing.T, dbPath string, userID int, teamName string) {
	t.Helper()

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}
	defer db.Close()

	if _, err := db.Exec(`UPDATE user_teams SET team_role = ? WHERE user_id = ? AND team_name = ?`, pgmodels.TeamRoleAdmin, userID, teamName); err != nil {
		t.Fatalf("promote user to team admin failed: %v", err)
	}
}