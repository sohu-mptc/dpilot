package processor

import (
	"fmt"
	"sync"
	"time"

	"github.com/sohu-mptc/dpilot/server/pkg/core/models"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb"
	"k8s.io/klog/v2"
)

// ProgressTracker tracks job execution progress with in-memory caching
type ProgressTracker struct {
	dpilotDB *dpilotdb.DPilotDB

	// In-memory cache to reduce database writes
	progressCache map[string]*models.JobExecutionProgress
	cacheMutex    sync.RWMutex

	// Update interval in milliseconds
	updateIntervalMs int64
	lastUpdateMs     map[string]int64
	lastUpdateMutex  sync.RWMutex
}

// NewProgressTracker creates a new progress tracker
func NewProgressTracker(dpilotDB *dpilotdb.DPilotDB, updateIntervalMs int64) *ProgressTracker {
	return &ProgressTracker{
		dpilotDB:         dpilotDB,
		progressCache:    make(map[string]*models.JobExecutionProgress),
		updateIntervalMs: updateIntervalMs,
		lastUpdateMs:     make(map[string]int64),
	}
}

// getKey generates a cache key for a job/projection combination
func (t *ProgressTracker) getKey(jobId int, projectionId int) string {
	return fmt.Sprintf("%d_%d", jobId, projectionId)
}

// UpdateProgress updates the progress for a job/projection
func (t *ProgressTracker) UpdateProgress(jobId int, projectionId int, stats *models.JobExecutionProgress) {
	key := t.getKey(jobId, projectionId)

	t.cacheMutex.Lock()
	defer t.cacheMutex.Unlock()

	// Update cache
	t.progressCache[key] = stats

	klog.V(4).InfoS("ProgressTracker::UpdateProgress",
		"JobId", jobId,
		"ProjectionId", projectionId,
		"TotalRows", stats.TotalRows,
		"CompletedRows", stats.CompletedRows,
		"SuccessRows", stats.SuccessRows,
		"FailedRows", stats.FailedRows)
}

// GetProgress retrieves the progress for a job/projection from cache
func (t *ProgressTracker) GetProgress(jobId int, projectionId int) *models.JobExecutionProgress {
	key := t.getKey(jobId, projectionId)

	t.cacheMutex.RLock()
	defer t.cacheMutex.RUnlock()

	if progress, exists := t.progressCache[key]; exists {
		return progress
	}
	return nil
}

// ShouldFlush checks if progress should be flushed to database
func (t *ProgressTracker) ShouldFlush(jobId int, projectionId int) bool {
	key := t.getKey(jobId, projectionId)

	t.lastUpdateMutex.RLock()
	lastUpdate, exists := t.lastUpdateMs[key]
	t.lastUpdateMutex.RUnlock()

	if !exists {
		return true
	}

	nowMs := time.Now().UnixMilli()
	return nowMs-lastUpdate > t.updateIntervalMs
}

// FlushToDatabase writes all cached progress to database
func (t *ProgressTracker) FlushToDatabase() {
	t.cacheMutex.RLock()
	progressesToFlush := make([]*models.JobExecutionProgress, 0, len(t.progressCache))
	for _, progress := range t.progressCache {
		progressesToFlush = append(progressesToFlush, progress)
	}
	t.cacheMutex.RUnlock()

	nowMs := time.Now().UnixMilli()

	for _, progress := range progressesToFlush {
		key := t.getKey(progress.JobId, progress.ProjectionId)

		// Check if we should flush this specific progress
		t.lastUpdateMutex.RLock()
		lastUpdate, exists := t.lastUpdateMs[key]
		t.lastUpdateMutex.RUnlock()

		if exists && nowMs-lastUpdate < t.updateIntervalMs {
			continue
		}

		// Update database
		if err := t.dpilotDB.UpdateJobExecutionProgress(progress); err != nil {
			klog.ErrorS(err, "ProgressTracker::FlushToDatabase failed",
				"JobId", progress.JobId,
				"ProjectionId", progress.ProjectionId)
			continue
		}

		// Update last flush time
		t.lastUpdateMutex.Lock()
		t.lastUpdateMs[key] = nowMs
		t.lastUpdateMutex.Unlock()

		klog.V(4).InfoS("ProgressTracker::FlushToDatabase",
			"JobId", progress.JobId,
			"ProjectionId", progress.ProjectionId,
			"Progress", *progress)
	}
}

// Clear removes all cached progress for a job
func (t *ProgressTracker) Clear(jobId int) {
	t.cacheMutex.Lock()
	defer t.cacheMutex.Unlock()

	keysToDelete := make([]string, 0)
	for key := range t.progressCache {
		// Check if key starts with jobId prefix
		if fmt.Sprintf("%d_", jobId) == key[:len(fmt.Sprintf("%d_", jobId))] {
			keysToDelete = append(keysToDelete, key)
		}
	}

	for _, key := range keysToDelete {
		delete(t.progressCache, key)
	}

	t.lastUpdateMutex.Lock()
	defer t.lastUpdateMutex.Unlock()

	for _, key := range keysToDelete {
		delete(t.lastUpdateMs, key)
	}

	klog.InfoS("ProgressTracker::Clear", "JobId", jobId, "ClearedCount", len(keysToDelete))
}
