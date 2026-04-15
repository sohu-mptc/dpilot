package dify

import (
	"sync"

	"github.com/sohu-mptc/dpilot/server/cmd/dpilot/app/configuration"
	"github.com/sohu-mptc/dpilot/server/pkg/core/repo/inter"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb"
	"k8s.io/klog/v2"
)

type DifyTaskGroupManager struct {
	taskGroups map[string]*DifyTaskGroup
	difyDb     *dpilotdb.DifyDB
	config     *configuration.EnvConfig
	sync.Mutex
}

func NewDifyTaskGroupManager(dpilotDB *dpilotdb.DPilotDB, config *configuration.EnvConfig) *DifyTaskGroupManager {
	return &DifyTaskGroupManager{
		taskGroups: make(map[string]*DifyTaskGroup),
		difyDb:     dpilotdb.GetDifyInstance(dpilotDB),
		config:     config,
	}
}

func (m *DifyTaskGroupManager) GetOrCreateTaskGroup(jobId int, groupId string, appId string, apiKey string, fieldName string) inter.TaskGroup {
	m.Lock()
	defer m.Unlock()
	taskGroup, exists := m.taskGroups[groupId]
	if !exists {
		taskGroup = NewDifyTaskGroup(jobId, groupId, appId, apiKey, fieldName)
		m.taskGroups[groupId] = taskGroup
		klog.InfoS("DifyTaskGroupCreated", "groupId", groupId)
	}
	return taskGroup
}

func (m *DifyTaskGroupManager) GetTaskGroup(groupId string) (inter.TaskGroup, bool) {
	m.Lock()
	defer m.Unlock()
	taskGroup, exists := m.taskGroups[groupId]
	if !exists {
		return nil, false
	}
	return taskGroup, true
}

// GetDifyTaskGroup returns the concrete DifyTaskGroup type for platform-specific operations
func (m *DifyTaskGroupManager) GetDifyTaskGroup(groupId string) (*DifyTaskGroup, bool) {
	m.Lock()
	defer m.Unlock()
	taskGroup, exists := m.taskGroups[groupId]
	return taskGroup, exists
}

// GetAllGroupIdsV2 -
// return <groupId, jobId>
func (m *DifyTaskGroupManager) GetAllGroupIdsV2() map[string]int {
	m.Lock()
	defer m.Unlock()
	groupIds := make(map[string]int)
	for groupId, taskGroup := range m.taskGroups {
		groupIds[groupId] = taskGroup.jobId
	}
	return groupIds
}

func (m *DifyTaskGroupManager) GetAllGroupIds() []string {
	m.Lock()
	defer m.Unlock()
	var groupIds []string
	for groupId := range m.taskGroups {
		groupIds = append(groupIds, groupId)
	}
	return groupIds
}

// RemoveTaskGroupsByJobId removes all task groups associated with a specific jobId
func (m *DifyTaskGroupManager) RemoveTaskGroupsByJobId(jobId int) {
	m.Lock()
	defer m.Unlock()
	for groupId, taskGroup := range m.taskGroups {
		if taskGroup.jobId == jobId {
			delete(m.taskGroups, groupId)
			klog.InfoS("DifyTaskGroupRemoved", "JobId", jobId, "GroupId", groupId)
		}
	}
}
