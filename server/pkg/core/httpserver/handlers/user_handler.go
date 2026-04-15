package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sohu-mptc/dpilot/server/cmd/dpilot/app/configuration"
	coreerrors "github.com/sohu-mptc/dpilot/server/pkg/core/errors"
	"github.com/sohu-mptc/dpilot/server/pkg/core/httpserver/response"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb/pgmodels"
	"github.com/sohu-mptc/dpilot/server/pkg/utils/jwtutils"
	"k8s.io/klog/v2"
)

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token string         `json:"token"`
	User  *pgmodels.User `json:"user"`
}

type LoginMetaResponse struct {
	ShowDefaultAdminHint bool `json:"show_default_admin_hint"`
}

type UserHandler struct {
	dpilotDB  *dpilotdb.DPilotDB
	envConfig *configuration.EnvConfig
}

func NewUserHandler(dpilotDB *dpilotdb.DPilotDB, envConfig *configuration.EnvConfig) *UserHandler {
	return &UserHandler{
		dpilotDB:  dpilotDB,
		envConfig: envConfig,
	}
}

func (m *UserHandler) getRequester(c *gin.Context) (*pgmodels.User, bool, bool) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		response.RespondError(c, http.StatusUnauthorized, "auth.missing_token", nil)
		return nil, false, false
	}

	userID, ok := userIDValue.(int)
	if !ok {
		response.RespondError(c, http.StatusUnauthorized, "auth.invalid_token", nil)
		return nil, false, false
	}

	requester, err := m.dpilotDB.GetUserByID(userID)
	if err != nil || requester == nil {
		response.RespondError(c, http.StatusUnauthorized, "auth.invalid_token", nil)
		return nil, false, false
	}

	roleValue, _ := c.Get("role")
	role, _ := roleValue.(string)
	isAdmin := role == pgmodels.RoleSysAdmin || requester.IsSysAdmin()

	return requester, isAdmin, true
}

func userBelongsToTeam(user *pgmodels.User, teamName string) bool {
	if user == nil {
		return false
	}

	for _, team := range user.Teams {
		if team.Name == teamName {
			return true
		}
	}

	return false
}

func getUserTeam(user *pgmodels.User, teamName string) *pgmodels.Team {
	if user == nil {
		return nil
	}

	for _, team := range user.Teams {
		if team.Name == teamName {
			return team
		}
	}

	return nil
}

func userIsTeamAdmin(user *pgmodels.User, teamName string) bool {
	team := getUserTeam(user, teamName)
	return team != nil && team.TeamRole == pgmodels.TeamRoleAdmin
}

func (m *UserHandler) requireCurrentTeamAdmin(c *gin.Context, requester *pgmodels.User, isAdmin bool) (string, bool) {
	currentTeam := c.GetHeader("X-Current-Team")
	if currentTeam == "" {
		response.RespondError(c, http.StatusForbidden, "auth.team_admin_required", nil)
		return "", false
	}

	team, err := m.dpilotDB.GetTeamByName(currentTeam)
	if err != nil || team == nil {
		response.RespondError(c, http.StatusBadRequest, "common.current_team_not_found", map[string]interface{}{"team": currentTeam})
		return "", false
	}

	if isAdmin {
		return currentTeam, true
	}

	if !userIsTeamAdmin(requester, currentTeam) {
		response.RespondError(c, http.StatusForbidden, "auth.team_admin_required", nil)
		return "", false
	}

	return currentTeam, true
}

func (m *UserHandler) isSysAdminRequest(c *gin.Context) bool {
	roleValue, _ := c.Get("role")
	role, _ := roleValue.(string)
	return role == pgmodels.RoleSysAdmin
}

func filterUsersByTeam(users []*pgmodels.User, teamName string) []*pgmodels.User {
	filteredUsers := make([]*pgmodels.User, 0)
	for _, user := range users {
		if userBelongsToTeam(user, teamName) {
			filteredUsers = append(filteredUsers, user)
		}
	}

	return filteredUsers
}

func filterUsersNotInTeam(users []*pgmodels.User, teamName string) []*pgmodels.User {
	filteredUsers := make([]*pgmodels.User, 0)
	for _, user := range users {
		if !userBelongsToTeam(user, teamName) {
			filteredUsers = append(filteredUsers, user)
		}
	}

	return filteredUsers
}

func (m *UserHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.RespondError(c, http.StatusBadRequest, "common.invalid_request", nil)
		return
	}

	// Validate user credentials
	user, err := m.dpilotDB.ValidateCredentials(req.Username, req.Password)
	if err != nil {
		response.RespondError(c, http.StatusUnauthorized, "user.login.failed", nil)
		klog.InfoS("LoginFailed", "User", req.Username, "Pwd", req.Password)
		return
	}

	// Check if user belongs to any team
	if user.Teams == nil || len(user.Teams) == 0 {
		response.RespondError(c, http.StatusUnauthorized, "common.user_not_in_team", nil)
		klog.InfoS("LoginFailedNoTeam", "User", req.Username)
		return
	}

	isAdmin := user.IsSysAdmin()

	// Generate token. Role field is platform-level role
	token, err := jwtutils.GenerateToken(
		user.ID,
		user.Username,
		user.Role,
		isAdmin,
		m.envConfig.Jwt.Secret,
		m.envConfig.Jwt.ExpireHours,
	)
	if err != nil {
		response.RespondError(c, http.StatusInternalServerError, "user.token_generate_failed", nil)
		return
	}

	c.JSON(http.StatusOK, LoginResponse{
		Token: token,
		User:  user,
	})
}

func (m *UserHandler) GetLoginMeta(c *gin.Context) {
	showHint, err := m.dpilotDB.ShouldShowDefaultAdminHint()
	if err != nil {
		response.RespondError(c, http.StatusInternalServerError, "user.login_meta_failed", nil)
		return
	}

	c.JSON(http.StatusOK, LoginMetaResponse{
		ShowDefaultAdminHint: showHint,
	})
}

func (m *UserHandler) GetCurrentUser(c *gin.Context) {
	userID, _ := c.Get("user_id")

	user, err := m.dpilotDB.GetUserByID(userID.(int))
	if err != nil {
		response.RespondError(c, http.StatusNotFound, "common.not_found.user", nil)
		return
	}

	c.JSON(http.StatusOK, user)
}

func (m *UserHandler) ChangePassword(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req pgmodels.PasswordChangeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.RespondError(c, http.StatusBadRequest, "common.invalid_request", nil)
		return
	}

	err := m.dpilotDB.ChangePassword(userID.(int), req.OldPassword, req.NewPassword)
	if err != nil {
		if errors.Is(err, coreerrors.ErrWrongOldPassword) {
			response.RespondError(c, http.StatusBadRequest, "user.password.old_incorrect", nil)
			return
		}
		response.RespondError(c, http.StatusBadRequest, "common.invalid_request", nil)
		return
	}

	response.RespondMessage(c, http.StatusOK, "user.password.change.success", nil, nil)
}

// GetAllUsers Get all users (admin)
// If request header has X-Current-Team, only return users from that team
func (m *UserHandler) GetAllUsers(c *gin.Context) {
	requester, isAdmin, ok := m.getRequester(c)
	if !ok {
		return
	}

	currentTeam := c.GetHeader("X-Current-Team")
	if !isAdmin {
		var hasCurrentTeamAdminRole bool
		if currentTeam != "" {
			hasCurrentTeamAdminRole = userIsTeamAdmin(requester, currentTeam)
		}
		if !hasCurrentTeamAdminRole {
			response.RespondError(c, http.StatusForbidden, "auth.team_admin_required", nil)
			return
		}
	}

	users, err := m.dpilotDB.GetAllUsers()
	if err != nil {
		response.RespondError(c, http.StatusInternalServerError, "user.list.failed", nil)
		return
	}

	if currentTeam != "" {
		c.JSON(http.StatusOK, filterUsersByTeam(users, currentTeam))
		return
	}

	c.JSON(http.StatusOK, users)
}

// GetUser Get single user (admin)
func (m *UserHandler) GetUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.RespondError(c, http.StatusBadRequest, "common.invalid_id", map[string]interface{}{"resource": "user"})
		return
	}

	requester, isAdmin, ok := m.getRequester(c)
	if !ok {
		return
	}

	user, err := m.dpilotDB.GetUserByID(id)
	if err != nil {
		response.RespondError(c, http.StatusNotFound, "common.not_found.user", nil)
		return
	}

	if !isAdmin {
		currentTeam, ok := m.requireCurrentTeamAdmin(c, requester, isAdmin)
		if !ok {
			return
		}
		if !userBelongsToTeam(user, currentTeam) {
			response.RespondError(c, http.StatusForbidden, "common.cross_team.user.list_forbidden", nil)
			return
		}
	}

	c.JSON(http.StatusOK, user)
}

// CreateUser Create user (admin)
// Team membership is determined by team_names in request body, not overridden by X-Current-Team
func (m *UserHandler) CreateUser(c *gin.Context) {
	var req pgmodels.UserCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.RespondError(c, http.StatusBadRequest, "common.invalid_request", nil)
		return
	}

	// Verify all teams exist
	for _, teamName := range req.TeamNames {
		team, err := m.dpilotDB.GetTeamByName(teamName)
		if err != nil || team == nil {
			response.RespondError(c, http.StatusBadRequest, "common.team_not_found_named", map[string]interface{}{"team": teamName})
			return
		}
	}

	err := m.dpilotDB.CreateUser(&req)
	if err != nil {
		if errors.Is(err, coreerrors.ErrUsernameExists) {
			response.RespondError(c, http.StatusBadRequest, "user.username_exists", nil)
			return
		}
		response.RespondError(c, http.StatusBadRequest, "common.invalid_request", nil)
		return
	}

	response.RespondMessage(c, http.StatusCreated, "user.create.success", nil, nil)
}

// UpdateUser Update user (admin)
// If request header has X-Current-Team, only allow updating users from that team and only modify that team
func (m *UserHandler) UpdateUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.RespondError(c, http.StatusBadRequest, "common.invalid_id", map[string]interface{}{"resource": "user"})
		return
	}

	var req pgmodels.UserUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.RespondError(c, http.StatusBadRequest, "common.invalid_request", nil)
		return
	}

	currentTeam := c.GetHeader("X-Current-Team")
	if currentTeam == "" && !m.isSysAdminRequest(c) {
		response.RespondError(c, http.StatusForbidden, "auth.team_admin_required", nil)
		return
	}
	if currentTeam != "" {
		requester, isAdmin, ok := m.getRequester(c)
		if !ok {
			return
		}
		currentTeam, ok = m.requireCurrentTeamAdmin(c, requester, isAdmin)
		if !ok {
			return
		}

		// Check if user exists and belongs to current team
		user, err := m.dpilotDB.GetUserByID(id)
		if err != nil || user == nil {
			response.RespondError(c, http.StatusNotFound, "common.not_found.user", nil)
			return
		}
		// Verify user belongs to current team
		belongsToCurrent := false
		for _, team := range user.Teams {
			if team.Name == currentTeam {
				belongsToCurrent = true
				break
			}
		}
		if !belongsToCurrent {
			response.RespondError(c, http.StatusForbidden, "common.cross_team.user.modify_forbidden", nil)
			return
		}
		// Team admin cannot modify team membership
		req.TeamNames = nil
	} else {
		// If team list is provided, verify all teams exist
		if req.TeamNames != nil {
			for _, teamName := range req.TeamNames {
				team, err := m.dpilotDB.GetTeamByName(teamName)
				if err != nil || team == nil {
					response.RespondError(c, http.StatusBadRequest, "common.team_not_found_named", map[string]interface{}{"team": teamName})
					return
				}
			}
		}
	}

	err = m.dpilotDB.UpdateUser(id, &req)
	if err != nil {
		response.RespondError(c, http.StatusBadRequest, "common.invalid_request", nil)
		return
	}

	if currentTeam != "" && req.IsCurrentTeamAdmin != nil {
		targetRole := pgmodels.TeamRoleMember
		if *req.IsCurrentTeamAdmin {
			targetRole = pgmodels.TeamRoleAdmin
		}
		if err = m.dpilotDB.UpdateUserTeamRole(id, currentTeam, targetRole); err != nil {
			response.RespondError(c, http.StatusBadRequest, "common.invalid_request", nil)
			return
		}
	}

	response.RespondMessage(c, http.StatusOK, "user.update.success", nil, nil)
}

// DeleteUser Delete user (admin)
// If request header has X-Current-Team, only remove user from current team
func (m *UserHandler) DeleteUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.RespondError(c, http.StatusBadRequest, "common.invalid_id", map[string]interface{}{"resource": "user"})
		return
	}

	// Not allowed to delete yourself
	currentUserID, _ := c.Get("user_id")
	if id == currentUserID.(int) {
		response.RespondError(c, http.StatusBadRequest, "common.forbidden.delete_self", nil)
		return
	}

	currentTeam := c.GetHeader("X-Current-Team")
	if currentTeam == "" && !m.isSysAdminRequest(c) {
		response.RespondError(c, http.StatusForbidden, "auth.team_admin_required", nil)
		return
	}
	if currentTeam != "" {
		requester, isAdmin, ok := m.getRequester(c)
		if !ok {
			return
		}
		currentTeam, ok = m.requireCurrentTeamAdmin(c, requester, isAdmin)
		if !ok {
			return
		}

		// Check if user exists and belongs to current team
		user, err := m.dpilotDB.GetUserByID(id)
		if err != nil || user == nil {
			response.RespondError(c, http.StatusNotFound, "common.not_found.user", nil)
			return
		}
		// Verify user belongs to current team
		belongsToCurrent := false
		for _, team := range user.Teams {
			if team.Name == currentTeam {
				belongsToCurrent = true
				break
			}
		}
		if !belongsToCurrent {
			response.RespondError(c, http.StatusForbidden, "common.cross_team.user.delete_forbidden", nil)
			return
		}

		if err := m.dpilotDB.RemoveUserFromTeam(id, currentTeam); err != nil {
			response.RespondError(c, http.StatusBadRequest, "common.invalid_request", nil)
			return
		}

		response.RespondMessage(c, http.StatusOK, "user.remove_from_team.success", nil, nil)
		return
	}

	err = m.dpilotDB.DeleteUser(id)
	if err != nil {
		response.RespondError(c, http.StatusBadRequest, "common.invalid_request", nil)
		return
	}

	response.RespondMessage(c, http.StatusOK, "user.delete.success", nil, nil)
}

// ResetPassword Reset user password (admin)
// If request header has X-Current-Team, only allow resetting password for users from that team
func (m *UserHandler) ResetPassword(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.RespondError(c, http.StatusBadRequest, "common.invalid_id", map[string]interface{}{"resource": "user"})
		return
	}

	var req pgmodels.PasswordResetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.RespondError(c, http.StatusBadRequest, "common.invalid_request", nil)
		return
	}

	currentTeam := c.GetHeader("X-Current-Team")
	if currentTeam == "" && !m.isSysAdminRequest(c) {
		response.RespondError(c, http.StatusForbidden, "auth.team_admin_required", nil)
		return
	}
	if currentTeam != "" {
		requester, isAdmin, ok := m.getRequester(c)
		if !ok {
			return
		}
		currentTeam, ok = m.requireCurrentTeamAdmin(c, requester, isAdmin)
		if !ok {
			return
		}

		// Check if user exists and belongs to current team
		user, err := m.dpilotDB.GetUserByID(id)
		if err != nil || user == nil {
			response.RespondError(c, http.StatusNotFound, "common.not_found.user", nil)
			return
		}
		// Verify user belongs to current team
		belongsToCurrent := false
		for _, team := range user.Teams {
			if team.Name == currentTeam {
				belongsToCurrent = true
				break
			}
		}
		if !belongsToCurrent {
			response.RespondError(c, http.StatusForbidden, "common.cross_team.user.reset_password_forbidden", nil)
			return
		}
	}

	err = m.dpilotDB.ResetPassword(id, req.NewPassword)
	if err != nil {
		response.RespondError(c, http.StatusBadRequest, "common.invalid_request", nil)
		return
	}

	response.RespondMessage(c, http.StatusOK, "user.password.reset.success", nil, nil)
}

// GetInviteCandidates returns the list of user candidates that can be invited to the current team
func (m *UserHandler) GetInviteCandidates(c *gin.Context) {
	requester, isAdmin, ok := m.getRequester(c)
	if !ok {
		return
	}

	currentTeam, ok := m.requireCurrentTeamAdmin(c, requester, isAdmin)
	if !ok {
		return
	}

	users, err := m.dpilotDB.GetAllUsers()
	if err != nil {
		response.RespondError(c, http.StatusInternalServerError, "user.list.failed", nil)
		return
	}

	c.JSON(http.StatusOK, filterUsersNotInTeam(users, currentTeam))
}

// InviteUserToTeam invites an existing user to join the current team
// Requires the X-Current-Team request header to specify the target team
func (m *UserHandler) InviteUserToTeam(c *gin.Context) {
	var req struct {
		UserID int `json:"user_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.RespondError(c, http.StatusBadRequest, "common.invalid_request", nil)
		return
	}

	currentTeam := c.GetHeader("X-Current-Team")
	if currentTeam == "" {
		response.RespondError(c, http.StatusBadRequest, "user.invite.team_required", nil)
		return
	}

	requester, isAdmin, ok := m.getRequester(c)
	if !ok {
		return
	}
	currentTeam, ok = m.requireCurrentTeamAdmin(c, requester, isAdmin)
	if !ok {
		return
	}

	// Check if user exists
	user, err := m.dpilotDB.GetUserByID(req.UserID)
	if err != nil || user == nil {
		response.RespondError(c, http.StatusNotFound, "common.not_found.user", nil)
		return
	}

	// Check if user is already in the team
	for _, t := range user.Teams {
		if t.Name == currentTeam {
			response.RespondError(c, http.StatusBadRequest, "user.invite.already_in_team", nil)
			return
		}
	}

	// Add user to team
	err = m.dpilotDB.AddUserToTeam(req.UserID, currentTeam)
	if err != nil {
		response.RespondError(c, http.StatusInternalServerError, "user.operation.add_to_team_failed", nil)
		return
	}

	response.RespondMessage(c, http.StatusOK, "user.invite.success", nil, nil)
}