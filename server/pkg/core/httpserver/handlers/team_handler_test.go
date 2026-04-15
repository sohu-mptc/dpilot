package handlers

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sohu-mptc/dpilot/server/cmd/dpilot/app/configuration"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb/pgmodels"
)

func TestTeamHandler_GetCurrentUserTeams_ReturnsOnlyCurrentUsersTeams(t *testing.T) {
	handler, userID := newTestTeamHandler(t)

	err := handler.dpilotDB.CreateTeam(&pgmodels.Team{
		Name:  "team_a",
		Title: "Team A",
	})
	if err != nil {
		t.Fatalf("seed team_a failed: %v", err)
	}

	err = handler.dpilotDB.CreateTeam(&pgmodels.Team{
		Name:  "team_b",
		Title: "Team B",
	})
	if err != nil {
		t.Fatalf("seed team_b failed: %v", err)
	}

	if err := handler.dpilotDB.AddUserToTeam(userID, "team_a"); err != nil {
		t.Fatalf("add user to team_a failed: %v", err)
	}
	if err := handler.dpilotDB.AddUserToTeam(userID, "team_b"); err != nil {
		t.Fatalf("add user to team_b failed: %v", err)
	}

	recorder := performRequestWithUserID(t, handler.GetCurrentUserTeams, userID)

	assertStatusCode(t, recorder, http.StatusOK)
	assertBodyContains(t, recorder.Body.String(), "team_a")
	assertBodyContains(t, recorder.Body.String(), "team_b")
}

func newTestTeamHandler(t *testing.T) (*TeamHandler, int) {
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

	db := dpilotdb.NewDPilotDB(config)
	user, err := db.GetUserByUsername("admin")
	if err != nil {
		t.Fatalf("load seeded admin failed: %v", err)
	}

	return NewTeamHandler(db), user.ID
}

func performRequestWithUserID(t *testing.T, handlerFunc gin.HandlerFunc, userID int) *httptest.ResponseRecorder {
	t.Helper()

	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	req, err := http.NewRequest(http.MethodGet, "/", nil)
	if err != nil {
		t.Fatalf("create request failed: %v", err)
	}
	context.Request = req
	context.Set("user_id", userID)

	handlerFunc(context)
	return recorder
}

func assertBodyContains(t *testing.T, body string, want string) {
	t.Helper()
	if !strings.Contains(body, want) {
		t.Fatalf("expected body to contain %q, got %s", want, body)
	}
}
