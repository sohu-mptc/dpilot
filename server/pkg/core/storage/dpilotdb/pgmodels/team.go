package pgmodels

import (
	"time"
)

const (
	RoleSysAdmin         = "sys_admin"
	RoleUser             = "user"
	DefaultAdminTeamName = "admin_team"
	TeamRoleAdmin        = "team_admin"
	TeamRoleMember       = "team_member"
)

type Team struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`  // Logical ID, unique identifier
	Title     string    `json:"title"` // Display name, shown on frontend pages
	TeamRole  string    `json:"team_role,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// IsAdminGroup checks if it's the default admin group
func (t *Team) IsAdminGroup() bool {
	return t != nil && t.Name == DefaultAdminTeamName
}

func (t *Team) IsTeamAdmin() bool {
	return t != nil && t.TeamRole == TeamRoleAdmin
}

type TeamCreateRequest struct {
	Name  string `json:"name" binding:"required"`
	Title string `json:"title" binding:"required"`
}

type TeamUpdateRequest struct {
	Title     string `json:"title" binding:"required"`
	MemberIDs []int  `json:"member_ids"` // Team member ID list, optional
}
