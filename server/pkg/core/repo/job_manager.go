package repo

import (
	"sync"

	"github.com/sohu-mptc/dpilot/server/pkg/core/models"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb"
	"k8s.io/klog/v2"
)

type JobManager struct {
	jobMap map[int]*models.Job
	difyDb *dpilotdb.DifyDB
	sync.Mutex
}

func NewJobManager(dpilotDB *dpilotdb.DPilotDB) *JobManager {
	return &JobManager{
		jobMap: make(map[int]*models.Job),
		difyDb: dpilotdb.GetDifyInstance(dpilotDB),
	}
}

func (m *JobManager) UpdateFullJobs(allJobs []*models.Job) {
	if allJobs == nil {
		return
	}
	m.Lock()
	defer m.Unlock()
	aliveJobIds := make(map[int]any)
	for _, job := range allJobs {
		jobId := job.GetId()
		aliveJobIds[jobId] = struct{}{}
		if _, found := m.jobMap[jobId]; found {
			continue
		}
		hasError := false
		for _, wfFunc := range job.WorkflowFunctions {
			if wfFunc.Platform != "dpilot" && wfFunc.Platform != "dify" {
				continue
			}
			appId := wfFunc.AppID
			workflow, err := m.difyDb.QueryWorkflowByAppId(appId)
			if err != nil {
				klog.ErrorS(err, "QueryWorkflowError", "JobId", jobId, "AppId", appId)
				continue
			}
			if workflow.Id == "" {
				klog.Warningf("WorkflowNotExists JobId:%d AppId:%s", jobId, appId)
				// TODO: Mark the user-submitted job as invalid
				hasError = true
				break
			}
			apiKeys := m.difyDb.QueryAppApiKey(appId)
			if len(apiKeys) == 0 {
				klog.Warningf("ApiKeyNotExists JobId:%d AppId:%s", jobId, appId)
				// TODO: Mark the user-submitted job as invalid
				hasError = true
				break
			}
			wfFunc.SetApiKey(apiKeys[0])
		}
		if hasError {
			klog.Warningf("AddJobFailed JobId:%d", jobId)
			return
		}
		m.jobMap[jobId] = job
		klog.InfoS("JobAdded", "JobId", jobId)
	}
	toDelete := make([]int, 0)
	for jobId := range m.jobMap {
		if _, found := aliveJobIds[jobId]; !found {
			toDelete = append(toDelete, jobId)
		}
	}
	for _, jobId := range toDelete {
		delete(m.jobMap, jobId)
		klog.InfoS("JobRemoved", "JobId", jobId)
	}
}

func (m *JobManager) GetJob(jobId int) *models.Job {
	m.Lock()
	defer m.Unlock()
	if job, exists := m.jobMap[jobId]; exists {
		return job
	}
	return nil
}

func (m *JobManager) GetAllJobIds() []int {
	jobIds := make([]int, 0)
	m.Lock()
	defer m.Unlock()
	for jobId := range m.jobMap {
		jobIds = append(jobIds, jobId)
	}
	return jobIds
}