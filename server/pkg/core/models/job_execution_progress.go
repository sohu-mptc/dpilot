package models

import "time"

// JobExecutionProgress represents the execution progress of a job
type JobExecutionProgress struct {
	Id             int       `json:"id"`
	JobId          int       `json:"job_id"`
	ProjectionId   int       `json:"projection_id"`
	TotalRows      int64     `json:"total_rows"`
	PendingRows    int64     `json:"pending_rows"`
	LoadingRows    int64     `json:"loading_rows"`
	ProcessingRows int64     `json:"processing_rows"`
	CompletedRows  int64     `json:"completed_rows"`
	SuccessRows    int64     `json:"success_rows"`
	FailedRows     int64     `json:"failed_rows"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// GetProgressPercent returns the progress percentage (0-100)
func (p *JobExecutionProgress) GetProgressPercent() int {
	if p.TotalRows == 0 {
		return 0
	}
	return int((p.CompletedRows * 100) / p.TotalRows)
}
