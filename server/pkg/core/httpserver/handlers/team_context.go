package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sohu-mptc/dpilot/server/pkg/core/httpserver/response"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb/pgmodels"
)

type teamRequestContext struct {
	CurrentTeam string
	IsSysAdmin  bool
}

func resolveTeamRequestContext(c *gin.Context, db *dpilotdb.DPilotDB, currentTeamRequired bool) (*teamRequestContext, bool) {
	roleValue, _ := c.Get("role")
	role, _ := roleValue.(string)
	isSysAdmin := role == pgmodels.RoleSysAdmin

	currentTeam := c.GetHeader("X-Current-Team")
	if currentTeam == "" {
		if currentTeamRequired {
			response.RespondError(c, http.StatusBadRequest, "common.current_team_required", nil)
			return nil, false
		}
		return &teamRequestContext{IsSysAdmin: isSysAdmin}, true
	}

	team, err := db.GetTeamByName(currentTeam)
	if err != nil || team == nil {
		response.RespondError(c, http.StatusBadRequest, "common.current_team_not_found", map[string]interface{}{"team": currentTeam})
		return nil, false
	}

	userIDValue, exists := c.Get("user_id")
	if !exists {
		response.RespondError(c, http.StatusUnauthorized, "auth.missing_token", nil)
		return nil, false
	}

	userID, ok := userIDValue.(int)
	if !ok {
		response.RespondError(c, http.StatusUnauthorized, "auth.invalid_token", nil)
		return nil, false
	}

	teams, err := db.GetUserTeams(userID)
	if err != nil {
		response.RespondError(c, http.StatusInternalServerError, "common.invalid_request", nil)
		return nil, false
	}

	belongsToCurrentTeam := false
	for _, membership := range teams {
		if membership.Name == currentTeam {
			belongsToCurrentTeam = true
			break
		}
	}

	if !belongsToCurrentTeam {
		response.RespondError(c, http.StatusForbidden, "common.current_team_forbidden", map[string]interface{}{"team": currentTeam})
		return nil, false
	}

	return &teamRequestContext{
		CurrentTeam: currentTeam,
		IsSysAdmin:  isSysAdmin,
	}, true
}
