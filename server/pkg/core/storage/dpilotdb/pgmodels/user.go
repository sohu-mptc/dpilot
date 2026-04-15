package pgmodels

import (
	"time"
)

type User struct {
	ID                 int       `json:"id"`
	Username           string    `json:"username"`
	Password           string    `json:"-"` // Not returned to frontend
	Role               string    `json:"role"`
	Email              string    `json:"email"`
	MustChangePassword bool      `json:"must_change_password"`
	Teams              []*Team   `json:"teams,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

func (u *User) IsSysAdmin() bool {
	return u != nil && u.Role == RoleSysAdmin
}

type UserCreateRequest struct {
	Username    string   `json:"username" binding:"required"`
	Password    string   `json:"password" binding:"required"`
	TeamNames   []string `json:"team_names" binding:"required"`
	Email       string   `json:"email"`
	IsTeamAdmin bool     `json:"is_team_admin"`
}

type UserUpdateRequest struct {
	Email              string   `json:"email"`
	TeamNames          []string `json:"team_names"`
	IsCurrentTeamAdmin *bool    `json:"is_current_team_admin,omitempty"`
}

type PasswordChangeRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required"`
}

type PasswordResetRequest struct {
	NewPassword string `json:"new_password" binding:"required"`
}
