package processor

import (
	"sync"
	"time"

	"github.com/sohu-mptc/dpilot/server/pkg/core/repo/dify"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb"
	difyengine "github.com/sohu-mptc/dpilot/server/pkg/platform/dify"
	"k8s.io/klog/v2"
)

// difyPlatformURLCacheTTL controls the validity period of the PlatformURL local cache.
// Within this period, the cached value is used directly to avoid querying the database on every Process() call.
// If the configuration changes, it will take effect automatically after at most one TTL period.
const difyPlatformURLCacheTTL = 10 * time.Second

type ApproachDifyTaskProcessor struct {
	taskGroupMgr  *dify.DifyTaskGroupManager
	taskRunEngine *difyengine.DifyTaskEngine
	dpilotDB      *dpilotdb.DPilotDB

	// platformURL local cache to avoid repeated database queries during high-frequency Process() calls
	urlCacheMu      sync.Mutex
	cachedURL       string
	urlCacheExpires time.Time
}

func NewApproachDifyTaskProcessor(taskGroupMgr *dify.DifyTaskGroupManager, taskRunEngine *difyengine.DifyTaskEngine, dpilotDB *dpilotdb.DPilotDB) *ApproachDifyTaskProcessor {
	return &ApproachDifyTaskProcessor{
		taskGroupMgr:  taskGroupMgr,
		taskRunEngine: taskRunEngine,
		dpilotDB:      dpilotDB,
	}
}

// getDifyPlatformURL returns the Dify platform URL.
// The result is cached locally for difyPlatformURLCacheTTL duration, and the database is re-queried only after expiration,
// significantly reducing database query count given that PlatformURL changes infrequently.
func (m *ApproachDifyTaskProcessor) getDifyPlatformURL() string {
	m.urlCacheMu.Lock()
	defer m.urlCacheMu.Unlock()

	if time.Now().Before(m.urlCacheExpires) {
		return m.cachedURL
	}

	config, err := m.dpilotDB.GetDifyConfig()
	if err != nil {
		klog.ErrorS(err, "ApproachDifyTaskProcessor:GetDifyConfigFailed")
		// On query failure, don't update cache; next Process() will retry
		return ""
	}
	m.cachedURL = config.PlatformURL
	m.urlCacheExpires = time.Now().Add(difyPlatformURLCacheTTL)
	return m.cachedURL
}

func (m *ApproachDifyTaskProcessor) Process() {
	platformURL := m.getDifyPlatformURL()
	if platformURL == "" {
		return
	}

	jobIds := m.taskGroupMgr.GetAllGroupIds()

	for _, jobId := range jobIds {
		taskGroup, exists := m.taskGroupMgr.GetDifyTaskGroup(jobId)
		if !exists {
			continue
		}
		if task := taskGroup.SelectOneTaskToStart(); task != nil {
			m.taskRunEngine.AddOneTask(jobId, task.ApiKey, task.TaskId, task.GetInputs(), m, platformURL)
		}
	}
}

func (m *ApproachDifyTaskProcessor) WorkflowPostRun(groupId string, taskId int64, results map[string]interface{}, err error) {
	klog.InfoS("WorkflowPostRun",
		"groupId", groupId,
		"taskId", taskId,
		"results", results,
		"err", err)
	taskGroup, exists := m.taskGroupMgr.GetDifyTaskGroup(groupId)
	if !exists {
		klog.Warningf("WorkflowPostRun:TaskGroupNotFound GroupId:%s", groupId)
		return
	}
	taskGroup.InformTaskSuccess(taskId, results, err)
}