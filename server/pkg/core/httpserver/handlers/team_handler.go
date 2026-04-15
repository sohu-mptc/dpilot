package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	coreerrors "github.com/sohu-mptc/dpilot/server/pkg/core/errors"
	"github.com/sohu-mptc/dpilot/server/pkg/core/httpserver/response"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb/pgmodels"
)

// TeamHandler Team handler
type TeamHandler struct {
	dpilotDB *dpilotdb.DPilotDB
}

// NewTeamHandler Create team handler
func NewTeamHandler(dpilotDB *dpilotdb.DPilotDB) *TeamHandler {
	return &TeamHandler{
		dpilotDB: dpilotDB,
	}
}

// GetAllTeams Get all teams list
func (h *TeamHandler) GetAllTeams(c *gin.Context) {
	teams, err := h.dpilotDB.GetAllTeams()
	if err != nil {
		response.RespondError(c, http.StatusInternalServerError, "common.invalid_request", nil)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": teams,
	})
}

// GetCurrentUserTeams Get current user's team list
func (h *TeamHandler) GetCurrentUserTeams(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.RespondError(c, http.StatusUnauthorized, "auth.missing_token", nil)
		return
	}

	teams, err := h.dpilotDB.GetUserTeams(userID.(int))
	if err != nil {
		response.RespondError(c, http.StatusInternalServerError, "common.invalid_request", nil)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": teams,
	})
}

// CreateTeam Create new team
func (h *TeamHandler) CreateTeam(c *gin.Context) {
	var req pgmodels.TeamCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.RespondError(c, http.StatusBadRequest, "common.invalid_request", nil)
		return
	}

	// Do not allow creating team with name = 'admin' (already exists)
	if req.Name == pgmodels.DefaultAdminTeamName {
		response.RespondError(c, http.StatusBadRequest, "team.name_reserved_admin", nil)
		return
	}

	// Check if team name already exists
	existing, err := h.dpilotDB.GetTeamByName(req.Name)
	if err == nil && existing != nil {
		response.RespondError(c, http.StatusBadRequest, "team.name_exists", nil)
		return
	}

	team := &pgmodels.Team{
		Name:  req.Name,
		Title: req.Title,
	}

	err = h.dpilotDB.CreateTeam(team)
	if err != nil {
		if errors.Is(err, coreerrors.ErrTeamNameExists) {
			response.RespondError(c, http.StatusBadRequest, "team.name_exists", nil)
			return
		}
		response.RespondError(c, http.StatusInternalServerError, "common.invalid_request", nil)
		return
	}

	response.RespondMessage(c, http.StatusOK, "team.create.success", nil, gin.H{"data": team})
}

// UpdateTeam Update team
func (h *TeamHandler) UpdateTeam(c *gin.Context) {
	name := c.Param("name")

	var req pgmodels.TeamUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.RespondError(c, http.StatusBadRequest, "common.invalid_request", nil)
		return
	}

	// Check if team exists
	existing, err := h.dpilotDB.GetTeamByName(name)
	if err != nil || existing == nil {
		response.RespondError(c, http.StatusNotFound, "common.not_found.team", nil)
		return
	}

	err = h.dpilotDB.UpdateTeam(name, &req)
	if err != nil {
		response.RespondError(c, http.StatusInternalServerError, "common.invalid_request", nil)
		return
	}

	// Get updated team
	updated, err := h.dpilotDB.GetTeamByName(name)
	if err != nil {
		response.RespondError(c, http.StatusInternalServerError, "common.invalid_request", nil)
		return
	}

	response.RespondMessage(c, http.StatusOK, "team.update.success", nil, gin.H{"data": updated})
}

// DeleteTeam Delete team
func (h *TeamHandler) DeleteTeam(c *gin.Context) {
	name := c.Param("name")

	// Do not allow deleting admin_team
	if name == pgmodels.DefaultAdminTeamName {
		response.RespondError(c, http.StatusBadRequest, "team.delete.admin_forbidden", nil)
		return
	}

	// Check if team can be deleted
	deletable, err := h.dpilotDB.IsTeamDeletable(name)
	if err != nil {
		response.RespondError(c, http.StatusInternalServerError, "common.invalid_request", nil)
		return
	}

	if !deletable {
		response.RespondError(c, http.StatusBadRequest, "team.delete.not_empty", nil)
		return
	}

	err = h.dpilotDB.DeleteTeam(name)
	if err != nil {
		response.RespondError(c, http.StatusInternalServerError, "common.invalid_request", nil)
		return
	}

	response.RespondMessage(c, http.StatusOK, "team.delete.success", nil, nil)
}