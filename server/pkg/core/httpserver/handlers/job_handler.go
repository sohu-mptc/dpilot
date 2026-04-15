package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	coreerrors "github.com/sohu-mptc/dpilot/server/pkg/core/errors"
	"github.com/sohu-mptc/dpilot/server/pkg/core/httpserver/response"
	"github.com/sohu-mptc/dpilot/server/pkg/core/models"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb/pgmodels"
)

type JobHandler struct {
	dpilotDB *dpilotdb.DPilotDB
}

func NewJobHandler(dpilotDB *dpilotdb.DPilotDB) *JobHandler {
	return &JobHandler{
		dpilotDB: dpilotDB,
	}
}

// GetJobs Get job list (supports pagination and status filtering)
func (h *JobHandler) GetJobs(c *gin.Context) {
	// Get pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	// Get status filter parameter
	var status *int
	if statusStr := c.Query("status"); statusStr != "" {
		if s, err := strconv.Atoi(statusStr); err == nil {
			status = &s
		}
	}

	teamCtx, ok := resolveTeamRequestContext(c, h.dpilotDB, false)
	if !ok {
		return
	}

	// Query job list
	var jobs []*pgmodels.Job
	var total int
	var err error

	if teamCtx.IsSysAdmin {
		jobs, total, err = h.dpilotDB.GetAllJobs(page, pageSize, status)
	} else {
		if teamCtx.CurrentTeam == "" {
			response.RespondError(c, http.StatusBadRequest, "common.current_team_required", nil)
			return
		}
		jobs, total, err = h.dpilotDB.GetJobsByTeamName(teamCtx.CurrentTeam, page, pageSize, status)
	}

	if err != nil {
		response.RespondError(c, http.StatusInternalServerError, "job.list.failed", nil)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": jobs,
		"pagination": gin.H{
			"page":       page,
			"page_size":  pageSize,
			"total":      total,
			"total_page": (total + pageSize - 1) / pageSize,
		},
	})
}

// CreateJob Create job
func (h *JobHandler) CreateJob(c *gin.Context) {
	var req struct {
		Title   string `json:"title"`
		Content string `json:"content" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.RespondError(c, http.StatusBadRequest, "common.invalid_request", nil)
		return
	}

	// Validate job content
	validationErrors, _ := ValidateJobContentWithPlatformConfig(req.Content, h.dpilotDB)
	if len(validationErrors) > 0 {
		response.RespondErrorWithDetails(c, http.StatusBadRequest, "job.validation.failed", nil, response.NormalizeValidationIssues(c, validationErrors))
		return
	}

	// Get current user
	username, exists := c.Get("username")
	if !exists {
		username = ""
	}
	usernameStr, ok := username.(string)
	if !ok {
		usernameStr = ""
	}

	teamCtx, ok := resolveTeamRequestContext(c, h.dpilotDB, true)
	if !ok {
		return
	}

	// Create job
	job := &pgmodels.Job{
		Title:     req.Title,
		Content:   req.Content,
		CreatedBy: usernameStr,
		Status:    0, // Default to stopped status
		TeamName:  teamCtx.CurrentTeam,
	}

	if err := h.dpilotDB.CreateJob(job); err != nil {
		response.RespondError(c, http.StatusInternalServerError, "job.create.failed", nil)
		return
	}

	response.RespondMessage(c, http.StatusOK, "job.create.success", nil, gin.H{"data": job})
}

// UpdateJob Update job
func (h *JobHandler) UpdateJob(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.RespondError(c, http.StatusBadRequest, "common.invalid_id", map[string]interface{}{"resource": "job"})
		return
	}

	var req struct {
		Title   string `json:"title"`
		Content string `json:"content" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.RespondError(c, http.StatusBadRequest, "common.invalid_request", nil)
		return
	}

	// Validate job content
	validationErrors, _ := ValidateJobContentWithPlatformConfig(req.Content, h.dpilotDB)
	if len(validationErrors) > 0 {
		response.RespondErrorWithDetails(c, http.StatusBadRequest, "job.validation.failed", nil, response.NormalizeValidationIssues(c, validationErrors))
		return
	}

	// Get job information
	job, err := h.dpilotDB.GetJobByID(id)
	if err != nil {
		response.RespondError(c, http.StatusNotFound, "common.not_found.job", nil)
		return
	}

	teamCtx, ok := resolveTeamRequestContext(c, h.dpilotDB, false)
	if !ok {
		return
	}
	if !teamCtx.IsSysAdmin {
		if teamCtx.CurrentTeam == "" {
			response.RespondError(c, http.StatusBadRequest, "common.current_team_required", nil)
			return
		}
		if job.TeamName != teamCtx.CurrentTeam {
			response.RespondError(c, http.StatusForbidden, "common.cross_team.job.modify_forbidden", nil)
			return
		}
	}

	// Check job status, running jobs cannot be modified
	if job.Status == 1 {
		response.RespondError(c, http.StatusBadRequest, "job.running_cannot_update", nil)
		return
	}

	// Update job content
	job.Title = req.Title
	job.Content = req.Content
	if err := h.dpilotDB.UpdateJob(job); err != nil {
		response.RespondError(c, http.StatusInternalServerError, "job.update.failed", nil)
		return
	}

	response.RespondMessage(c, http.StatusOK, "job.update.success", nil, gin.H{"data": job})
}

// DeleteJob Delete job
func (h *JobHandler) DeleteJob(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.RespondError(c, http.StatusBadRequest, "common.invalid_id", map[string]interface{}{"resource": "job"})
		return
	}

	// Team permission check
	job, err := h.dpilotDB.GetJobByID(id)
	if err != nil {
		response.RespondError(c, http.StatusNotFound, "common.not_found.job", nil)
		return
	}
	teamCtx, ok := resolveTeamRequestContext(c, h.dpilotDB, false)
	if !ok {
		return
	}
	if !teamCtx.IsSysAdmin {
		if teamCtx.CurrentTeam == "" {
			response.RespondError(c, http.StatusBadRequest, "common.current_team_required", nil)
			return
		}
		if job.TeamName != teamCtx.CurrentTeam {
			response.RespondError(c, http.StatusForbidden, "common.cross_team.job.delete_forbidden", nil)
			return
		}
	}

	if err := h.dpilotDB.DeleteJob(id); err != nil {
		if errors.Is(err, coreerrors.ErrJobRunningCannotDelete) {
			response.RespondError(c, http.StatusBadRequest, "job.running_cannot_delete", nil)
			return
		}
		response.RespondError(c, http.StatusBadRequest, "common.invalid_request", nil)
		return
	}

	response.RespondMessage(c, http.StatusOK, "job.delete.success", nil, nil)
}

// UpdateJobStatus Update job status (start/stop)
func (h *JobHandler) UpdateJobStatus(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.RespondError(c, http.StatusBadRequest, "common.invalid_id", map[string]interface{}{"resource": "job"})
		return
	}

	// Team permission check
	job, err := h.dpilotDB.GetJobByID(id)
	if err != nil {
		response.RespondError(c, http.StatusNotFound, "common.not_found.job", nil)
		return
	}
	teamCtx, ok := resolveTeamRequestContext(c, h.dpilotDB, false)
	if !ok {
		return
	}
	if !teamCtx.IsSysAdmin {
		if teamCtx.CurrentTeam == "" {
			response.RespondError(c, http.StatusBadRequest, "common.current_team_required", nil)
			return
		}
		if job.TeamName != teamCtx.CurrentTeam {
			response.RespondError(c, http.StatusForbidden, "common.cross_team.job.status_forbidden", nil)
			return
		}
	}

	var req struct {
		Status *int `json:"status" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.RespondError(c, http.StatusBadRequest, "common.invalid_request", nil)
		return
	}

	// Validate status value
	if req.Status == nil || (*req.Status != 0 && *req.Status != 1) {
		response.RespondError(c, http.StatusBadRequest, "job.status.invalid", nil)
		return
	}

	if *req.Status == 1 {
		validationErrors, err := ValidateJobStartWithDetails(job.Content, h.dpilotDB)
		if err != nil {
			response.RespondError(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		if len(validationErrors) > 0 {
			response.RespondErrorWithDetails(c, http.StatusBadRequest, "job.validation.failed", nil, response.NormalizeValidationIssues(c, validationErrors))
			return
		}
	}

	if err := h.dpilotDB.UpdateJobStatus(id, *req.Status); err != nil {
		response.RespondError(c, http.StatusInternalServerError, "job.status.update.failed", nil)
		return
	}

	statusCode := "job.status.stopped"
	if *req.Status == 1 {
		statusCode = "job.status.running"
	}

	response.RespondMessage(c, http.StatusOK, "job.status.updated", map[string]interface{}{
		"status": response.Translate(c, statusCode, nil),
	}, nil)
}

// BatchDeleteJobs Batch delete jobs
func (h *JobHandler) BatchDeleteJobs(c *gin.Context) {
	var req struct {
		IDs []int `json:"ids" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.RespondError(c, http.StatusBadRequest, "common.invalid_request", nil)
		return
	}

	if len(req.IDs) == 0 {
		response.RespondError(c, http.StatusBadRequest, "job.batch_delete.empty_ids", nil)
		return
	}

	// Team permission check
	teamCtx, ok := resolveTeamRequestContext(c, h.dpilotDB, false)
	if !ok {
		return
	}
	if !teamCtx.IsSysAdmin {
		if teamCtx.CurrentTeam == "" {
			response.RespondError(c, http.StatusBadRequest, "common.current_team_required", nil)
			return
		}
		for _, id := range req.IDs {
			job, err := h.dpilotDB.GetJobByID(id)
			if err != nil {
				response.RespondError(c, http.StatusNotFound, "job.not_found_with_id", map[string]interface{}{"id": id, "reason": response.Translate(c, "common.not_found.job", nil)})
				return
			}
			if job.TeamName != teamCtx.CurrentTeam {
				response.RespondError(c, http.StatusForbidden, "job.cross_team.delete_forbidden_with_id", map[string]interface{}{"id": id})
				return
			}
		}
	}

	// Batch delete jobs
	successCount, failedJobs, err := h.dpilotDB.BatchDeleteJobs(req.IDs)
	if err != nil {
		response.RespondError(c, http.StatusInternalServerError, "job.batch_delete.failed", nil)
		return
	}

	for _, item := range failedJobs {
		if code, ok := item["reason_code"].(string); ok {
			var params map[string]interface{}
			if p, ok := item["reason_params"].(map[string]interface{}); ok {
				params = p
			}
			item["reason"] = response.Translate(c, code, params)
		}
	}

	// If there are failed jobs, return detailed information
	if len(failedJobs) > 0 {
		response.RespondMessage(c, http.StatusOK, "job.batch_delete.partial_success", nil, gin.H{
			"success_count": successCount,
			"failed_count":  len(failedJobs),
			"failed_jobs":   failedJobs,
		})
		return
	}

	response.RespondMessage(c, http.StatusOK, "job.batch_delete.success", nil, gin.H{
		"success_count": successCount,
	})
}

// GetJobExecutionProgress Get job execution progress
func (h *JobHandler) GetJobExecutionProgress(c *gin.Context) {
	jobId, err := strconv.Atoi(c.Param("jobId"))
	if err != nil {
		response.RespondError(c, http.StatusBadRequest, "common.invalid_id", map[string]interface{}{"resource": "job"})
		return
	}

	// Team permission check
	job, err := h.dpilotDB.GetJobByID(jobId)
	if err != nil {
		response.RespondError(c, http.StatusNotFound, "common.not_found.job", nil)
		return
	}
	teamCtx, ok := resolveTeamRequestContext(c, h.dpilotDB, false)
	if !ok {
		return
	}
	if !teamCtx.IsSysAdmin {
		if teamCtx.CurrentTeam == "" {
			response.RespondError(c, http.StatusBadRequest, "common.current_team_required", nil)
			return
		}
		if job.TeamName != teamCtx.CurrentTeam {
			response.RespondError(c, http.StatusForbidden, "common.cross_team.job.progress_forbidden", nil)
			return
		}
	}

	projectionId, _ := strconv.Atoi(c.DefaultQuery("projectionId", "0"))

	progress, err := h.dpilotDB.GetJobExecutionProgress(jobId, projectionId)
	if err != nil {
		response.RespondError(c, http.StatusInternalServerError, "job.progress.fetch_failed", nil)
		return
	}

	if progress == nil {
		c.JSON(http.StatusOK, gin.H{
			"data": nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": progress,
	})
}

// GetJobExecutionProgressList Get progress of all projections for job
func (h *JobHandler) GetJobExecutionProgressList(c *gin.Context) {
	jobId, err := strconv.Atoi(c.Param("jobId"))
	if err != nil {
		response.RespondError(c, http.StatusBadRequest, "common.invalid_id", map[string]interface{}{"resource": "job"})
		return
	}

	// Team permission check
	job, err := h.dpilotDB.GetJobByID(jobId)
	if err != nil {
		response.RespondError(c, http.StatusNotFound, "common.not_found.job", nil)
		return
	}
	teamCtx, ok := resolveTeamRequestContext(c, h.dpilotDB, false)
	if !ok {
		return
	}
	if !teamCtx.IsSysAdmin {
		if teamCtx.CurrentTeam == "" {
			response.RespondError(c, http.StatusBadRequest, "common.current_team_required", nil)
			return
		}
		if job.TeamName != teamCtx.CurrentTeam {
			response.RespondError(c, http.StatusForbidden, "common.cross_team.job.progress_forbidden", nil)
			return
		}
	}

	progressList, err := h.dpilotDB.GetJobExecutionProgressList(jobId)
	if err != nil {
		response.RespondError(c, http.StatusInternalServerError, "job.progress_list.fetch_failed", nil)
		return
	}

	if progressList == nil {
		progressList = make([]*models.JobExecutionProgress, 0)
	}

	c.JSON(http.StatusOK, gin.H{
		"data": progressList,
	})
}