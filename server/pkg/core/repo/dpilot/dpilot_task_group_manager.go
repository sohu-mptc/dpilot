package dpilot

import (
	"sync"

	"github.com/sohu-mptc/dpilot/server/cmd/dpilot/app/configuration"
	"github.com/sohu-mptc/dpilot/server/pkg/core/constant"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	"github.com/sohu-mptc/dpilot/server/pkg/core/repo/inter"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb"
	"k8s.io/klog/v2"
)

type DPilotTaskGroupManager struct {
	// <groupId, DPilotTaskGroup>
	// groupId = jobId + workflowFunction.index
	taskGroups map[string]*DPilotTaskGroup
	difyDb     *dpilotdb.DifyDB
	config     *configuration.EnvConfig
	sync.Mutex
}

func NewDPilotTaskGroupManager(dpilotDB *dpilotdb.DPilotDB, config *configuration.EnvConfig) *DPilotTaskGroupManager {
	return &DPilotTaskGroupManager{
		taskGroups: make(map[string]*DPilotTaskGroup),
		difyDb:     dpilotdb.GetDifyInstance(dpilotDB),
		config:     config,
	}
}

func (m *DPilotTaskGroupManager) GetOrCreateTaskGroup(jobId int, groupId string, appId string, apiKey string, fieldName string) inter.TaskGroup {
	workflowEntity, err := m.difyDb.QueryWorkflowByAppId(appId)
	if err != nil {
		klog.ErrorS(err, "GetWorkflowFailed", "appId", appId)
		return nil
	}
	workflow := workflowEntity.ToWorkflow()
	tenantId := workflow.TenantId
	models, err := m.difyDb.QueryProviderModels(tenantId)
	if err != nil || len(models) == 0 {
		klog.ErrorS(err, "GetProviderModelsFailed", "tenantId", tenantId)
		return nil
	}

	credentialIdMap := make(map[string]struct{})
	credentialIds := make([]string, 0)
	for _, model := range models {
		if _, found := credentialIdMap[model.CredentialId]; !found {
			credentialIdMap[model.CredentialId] = struct{}{}
			credentialIds = append(credentialIds, model.CredentialId)
		}
	}

	encryptedConfigMap, err := m.difyDb.QueryEncryptedConfigByIds(credentialIds)
	if err != nil {
		klog.ErrorS(err, "GetEncryptedConfigFailed", "credentialIds", credentialIds)
		return nil
	}
	var providerModels []*difymodels.ProviderModel
	for _, model := range models {
		if !model.IsValid {
			continue
		}
		modelType := constant.FromModelTypeString(model.ModelType)
		if modelType == constant.UNKNOWN {
			continue
		}
		if _, found := encryptedConfigMap[model.CredentialId]; !found {
			klog.ErrorS(nil, "EncryptedConfigNotFound", "credentialId", model.CredentialId)
			continue
		}
		providerModel := model.ToProviderModel(encryptedConfigMap[model.CredentialId])
		providerModels = append(providerModels, providerModel)
	}

	m.Lock()
	defer m.Unlock()
	taskGroup, exists := m.taskGroups[groupId]
	if !exists {
		taskGroup = NewDPilotTaskGroup(jobId, groupId, appId, apiKey, fieldName, m.config.Variables, workflow, providerModels)
		m.taskGroups[groupId] = taskGroup
		klog.InfoS("DPilotTaskGroupCreated", "groupId", groupId)
	} else {
		taskGroup.CheckWorkflow(workflow) // update workflow
	}
	return taskGroup
}

func (m *DPilotTaskGroupManager) GetTaskGroup(groupId string) (inter.TaskGroup, bool) {
	m.Lock()
	defer m.Unlock()
	taskGroup, exists := m.taskGroups[groupId]
	if !exists {
		return nil, false
	}
	return taskGroup, true
}

// GetDPilotTaskGroup returns the concrete DPilotTaskGroup type for platform-specific operations
func (m *DPilotTaskGroupManager) GetDPilotTaskGroup(groupId string) (*DPilotTaskGroup, bool) {
	m.Lock()
	defer m.Unlock()
	taskGroup, exists := m.taskGroups[groupId]
	return taskGroup, exists
}

// GetAllGroupIdsV2 -
// return <groupId, jobId>
func (m *DPilotTaskGroupManager) GetAllGroupIdsV2() map[string]int {
	m.Lock()
	defer m.Unlock()
	groupIds := make(map[string]int)
	for groupId, taskGroup := range m.taskGroups {
		groupIds[groupId] = taskGroup.jobId
	}
	return groupIds
}

func (m *DPilotTaskGroupManager) GetAllGroupIds() []string {
	m.Lock()
	defer m.Unlock()
	var groupIds []string
	for groupId := range m.taskGroups {
		groupIds = append(groupIds, groupId)
	}
	return groupIds
}

// RemoveTaskGroupsByJobId removes all task groups associated with a specific jobId
func (m *DPilotTaskGroupManager) RemoveTaskGroupsByJobId(jobId int) {
	m.Lock()
	defer m.Unlock()
	for groupId, taskGroup := range m.taskGroups {
		if taskGroup.jobId == jobId {
			delete(m.taskGroups, groupId)
			klog.InfoS("DPilotTaskGroupRemoved", "JobId", jobId, "GroupId", groupId)
		}
	}
}
