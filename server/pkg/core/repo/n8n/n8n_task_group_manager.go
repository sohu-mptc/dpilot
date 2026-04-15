package n8n

import (
	"sync"

	"github.com/sohu-mptc/dpilot/server/pkg/core/repo/inter"
	"k8s.io/klog/v2"
)

type N8NTaskGroupManager struct {
	taskGroups map[string]*N8NTaskGroup
	sync.Mutex
}

func NewN8NTaskGroupManager() *N8NTaskGroupManager {
	return &N8NTaskGroupManager{
		taskGroups: make(map[string]*N8NTaskGroup),
	}
}

func (m *N8NTaskGroupManager) GetOrCreateTaskGroup(jobId int, groupId string, appId string, _ string, fieldName string) inter.TaskGroup {
	m.Lock()
	defer m.Unlock()
	taskGroup, exists := m.taskGroups[groupId]
	if !exists {
		taskGroup = NewN8NTaskGroup(jobId, groupId, appId, fieldName)
		m.taskGroups[groupId] = taskGroup
		klog.InfoS("N8NTaskGroupCreated", "groupId", groupId)
	}
	return taskGroup
}

func (m *N8NTaskGroupManager) GetTaskGroup(groupId string) (inter.TaskGroup, bool) {
	m.Lock()
	defer m.Unlock()
	taskGroup, exists := m.taskGroups[groupId]
	if !exists {
		return nil, false
	}
	return taskGroup, true
}

// GetN8NTaskGroup returns the concrete DifyTaskGroup type for platform-specific operations
func (m *N8NTaskGroupManager) GetN8NTaskGroup(groupId string) (*N8NTaskGroup, bool) {
	m.Lock()
	defer m.Unlock()
	taskGroup, exists := m.taskGroups[groupId]
	return taskGroup, exists
}

// GetAllGroupIdsV2 -
// return <groupId, jobId>
func (m *N8NTaskGroupManager) GetAllGroupIdsV2() map[string]int {
	m.Lock()
	defer m.Unlock()
	groupIds := make(map[string]int)
	for groupId, taskGroup := range m.taskGroups {
		groupIds[groupId] = taskGroup.jobId
	}
	return groupIds
}

func (m *N8NTaskGroupManager) GetAllGroupIds() []string {
	m.Lock()
	defer m.Unlock()
	var groupIds []string
	for groupId := range m.taskGroups {
		groupIds = append(groupIds, groupId)
	}
	return groupIds
}

// RemoveTaskGroupsByJobId removes all task groups associated with a specific jobId
func (m *N8NTaskGroupManager) RemoveTaskGroupsByJobId(jobId int) {
	m.Lock()
	defer m.Unlock()
	for groupId, taskGroup := range m.taskGroups {
		if taskGroup.jobId == jobId {
			delete(m.taskGroups, groupId)
			klog.InfoS("N8NTaskGroupRemoved", "JobId", jobId, "GroupId", groupId)
		}
	}
}
