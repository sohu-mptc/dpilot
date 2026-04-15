package processor

import (
	"sync"
	"time"

	"github.com/sohu-mptc/dpilot/server/pkg/core/repo/n8n"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb"
	n8nengine "github.com/sohu-mptc/dpilot/server/pkg/platform/n8n"
	"k8s.io/klog/v2"
)

// n8nPlatformURLCacheTTL controls the validity period of the PlatformURL local cache.
// Within this period, the cached value is used directly to avoid querying the database on every Process() call.
// If the configuration changes, it will take effect automatically after at most one TTL period.
const n8nPlatformURLCacheTTL = 10 * time.Second

type ApproachN8NTaskProcessor struct {
	taskGroupMgr  *n8n.N8NTaskGroupManager
	taskRunEngine *n8nengine.N8NTaskEngine
	dpilotDB      *dpilotdb.DPilotDB

	// platformURL local cache to avoid repeated database queries during high-frequency Process() calls
	urlCacheMu      sync.Mutex
	cachedURL       string
	urlCacheExpires time.Time
}

func NewApproachN8NTaskProcessor(
	taskGroupMgr *n8n.N8NTaskGroupManager,
	taskRunEngine *n8nengine.N8NTaskEngine,
	dpilotDB *dpilotdb.DPilotDB) *ApproachN8NTaskProcessor {
	return &ApproachN8NTaskProcessor{
		taskGroupMgr:  taskGroupMgr,
		taskRunEngine: taskRunEngine,
		dpilotDB:      dpilotDB,
	}
}

// getN8NPlatformURL returns the N8N platform URL.
// The result is cached locally for n8nPlatformURLCacheTTL duration, and the database is re-queried only after expiration,
// significantly reducing database query count given that PlatformURL changes infrequently.
func (m *ApproachN8NTaskProcessor) getN8NPlatformURL() string {
	m.urlCacheMu.Lock()
	defer m.urlCacheMu.Unlock()

	if time.Now().Before(m.urlCacheExpires) {
		return m.cachedURL
	}

	config, err := m.dpilotDB.GetN8NConfig()
	if err != nil {
		klog.ErrorS(err, "ApproachN8NTaskProcessor:GetN8NConfigFailed")
		// On query failure, don't update cache; next Process() will retry
		return ""
	}
	m.cachedURL = config.PlatformURL
	m.urlCacheExpires = time.Now().Add(n8nPlatformURLCacheTTL)
	return m.cachedURL
}

func (m *ApproachN8NTaskProcessor) Process() {
	platformURL := m.getN8NPlatformURL()
	if platformURL == "" {
		return
	}

	jobIds := m.taskGroupMgr.GetAllGroupIds()

	for _, jobId := range jobIds {
		taskGroup, exists := m.taskGroupMgr.GetN8NTaskGroup(jobId)
		if !exists {
			continue
		}
		if task := taskGroup.SelectOneTaskToStart(); task != nil {
			m.taskRunEngine.AddOneTask(jobId, task.AppId, task.TaskId, task.GetInputs(), m, platformURL)
		}
	}
}

func (m *ApproachN8NTaskProcessor) WorkflowPostRun(groupId string, taskId int64, results map[string]interface{}, err error) {
	klog.InfoS("WorkflowPostRun",
		"groupId", groupId,
		"taskId", taskId,
		"results", results,
		"err", err)
	taskGroup, exists := m.taskGroupMgr.GetN8NTaskGroup(groupId)
	if !exists {
		klog.Warningf("WorkflowPostRun:TaskGroupNotFound GroupId:%s", groupId)
		return
	}
	taskGroup.InformTaskSuccess(taskId, results, err)
}