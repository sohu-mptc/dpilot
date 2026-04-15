package pgmodels

import "time"

// Job model
type Job struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Status    int       `json:"status"`    // 0为停止, 1为运行
	TeamName  string    `json:"team_name"` // 所属团队
}