package processor

import (
	"testing"

	"github.com/sohu-mptc/dpilot/server/cmd/dpilot/app/configuration"
	"github.com/sohu-mptc/dpilot/server/pkg/core/models"
	"github.com/sohu-mptc/dpilot/server/pkg/core/repo/dify"
	"github.com/sohu-mptc/dpilot/server/pkg/core/repo/dpilot"
	"github.com/sohu-mptc/dpilot/server/pkg/core/repo/inter"
	"github.com/sohu-mptc/dpilot/server/pkg/core/repo/n8n"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/data/datamodel"
)

// MockTaskGroup is mock implementation of TaskGroup interface
type MockTaskGroup struct {
	processingTaskCount int64
	failedTaskCount     int64
	recycled            bool
	fieldName           string
}

func (m *MockTaskGroup) AddTask(taskId int64, dataRecord *datamodel.DataRecord) {}
func (m *MockTaskGroup) GetTask(taskId int64) interface{}                       { return nil }
func (m *MockTaskGroup) RemoveTask(taskId int64)                                {}
func (m *MockTaskGroup) RecycleObsoleteTasks()                                  { m.recycled = true }
func (m *MockTaskGroup) GetFieldName() string                                   { return m.fieldName }
func (m *MockTaskGroup) InformTaskOutputDone(taskId int64, err error)           {}
func (m *MockTaskGroup) SelectTaskToOutput() inter.TaskOutputContext            { return nil }
func (m *MockTaskGroup) GetProcessingTaskCount() int64                          { return m.processingTaskCount }
func (m *MockTaskGroup) GetCompletedTaskCount() int64                           { return 0 }
func (m *MockTaskGroup) GetSuccessTaskCount() int64                             { return 0 }
func (m *MockTaskGroup) GetFailedTaskCount() int64                              { return m.failedTaskCount }

// MockTaskGroupManager is mock implementation of TaskGroupManager interface
type MockTaskGroupManager struct {
	taskGroups map[string]inter.TaskGroup
	groupIdsV2 map[string]int
}

func NewMockTaskGroupManager() *MockTaskGroupManager {
	return &MockTaskGroupManager{
		taskGroups: make(map[string]inter.TaskGroup),
		groupIdsV2: make(map[string]int),
	}
}

func (m *MockTaskGroupManager) GetOrCreateTaskGroup(jobId int, groupId, appId, apiKey, fieldName string) inter.TaskGroup {
	if tg, exists := m.taskGroups[groupId]; exists {
		return tg
	}
	tg := &MockTaskGroup{fieldName: fieldName}
	m.taskGroups[groupId] = tg
	m.groupIdsV2[groupId] = jobId
	return tg
}

func (m *MockTaskGroupManager) GetTaskGroup(groupId string) (inter.TaskGroup, bool) {
	tg, exists := m.taskGroups[groupId]
	return tg, exists
}

func (m *MockTaskGroupManager) GetAllGroupIdsV2() map[string]int {
	return m.groupIdsV2
}

func (m *MockTaskGroupManager) GetAllGroupIds() []string {
	ids := make([]string, 0, len(m.taskGroups))
	for id := range m.taskGroups {
		ids = append(ids, id)
	}
	return ids
}

// RemoveTaskGroupsByJobId mock implementation
func (m *MockTaskGroupManager) RemoveTaskGroupsByJobId(jobId int) {
	for groupId, currJobId := range m.groupIdsV2 {
		if currJobId == jobId {
			delete(m.taskGroups, groupId)
			delete(m.groupIdsV2, groupId)
		}
	}
}

// AddTestTaskGroup Add a test task group
func (m *MockTaskGroupManager) AddTestTaskGroup(groupId string, jobId int, processingCount int64) {
	tg := &MockTaskGroup{
		processingTaskCount: processingCount,
		fieldName:           "test_field",
	}
	m.taskGroups[groupId] = tg
	m.groupIdsV2[groupId] = jobId
}

func TestApproachDataIOProcessor_recycleTaskGroupTasks_CountFailedRows(t *testing.T) {
	manager := NewMockTaskGroupManager()
	manager.taskGroups["1_0_test_func_result"] = &MockTaskGroup{
		fieldName:       "result",
		failedTaskCount: 1,
	}
	manager.groupIdsV2["1_0_test_func_result"] = 1

	processor := &ApproachDataIOProcessor{
		taskGroupManagers: map[string]inter.TaskGroupManager{
			"dify": manager,
		},
		projectionProcessStat: make(map[string]*models.JobExecutionProgress),
	}

	processor.recycleTaskGroupTasks()

	progress, exists := processor.projectionProcessStat["1_0"]
	if !exists {
		t.Fatalf("projectionProcessStat did not record failure count")
	}
	if progress.FailedRows != 1 {
		t.Fatalf("FailedRows=%d, want 1", progress.FailedRows)
	}

	taskGroup, _ := manager.GetTaskGroup("1_0_test_func_result")
	mockGroup := taskGroup.(*MockTaskGroup)
	if !mockGroup.recycled {
		t.Fatalf("RecycleObsoleteTasks was not called")
	}
}

func TestApproachDataIOProcessor_isTaskEligibleForOutput(t *testing.T) {
	processor := &ApproachDataIOProcessor{}

	tests := []struct {
		name string
		task interface{}
		want bool
	}{
		{
			name: "dpilot output stage",
			task: &dpilot.DPilotTask{},
			want: false,
		},
		{
			name: "dpilot failed stage",
			task: &dpilot.DPilotTask{},
			want: false,
		},
		{
			name: "dify output stage",
			task: &dify.DifyTask{},
			want: false,
		},
		{
			name: "n8n output stage",
			task: &n8n.N8NTask{},
			want: false,
		},
	}

	tests[0].task.(*dpilot.DPilotTask).SetStage(dpilot.DPilotTaskStageOutput)
	tests[1].task.(*dpilot.DPilotTask).SetStage(dpilot.DPilotTaskStageFailed)
	tests[2].task.(*dify.DifyTask).SetStage(dify.DifyTaskStageOutput)
	tests[3].task.(*n8n.N8NTask).SetStage(n8n.N8NTaskStageOutput)
	tests[2].want = true
	tests[3].want = true
	tests[0].want = true

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := processor.isTaskEligibleForOutput(tt.task)
			if got != tt.want {
				t.Fatalf("isTaskEligibleForOutput() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestApproachDataIOProcessor_getJobProcessingTaskCount(t *testing.T) {
	tests := []struct {
		name          string
		setupManager  func() *MockTaskGroupManager
		jobId         int
		expectedCount int64
	}{
		{
			name: "no task groups",
			setupManager: func() *MockTaskGroupManager {
				return NewMockTaskGroupManager()
			},
			jobId:         1,
			expectedCount: 0,
		},
		{
			name: "single job single task group",
			setupManager: func() *MockTaskGroupManager {
				mgr := NewMockTaskGroupManager()
				mgr.AddTestTaskGroup("1_1_test_func_test_field", 1, 5)
				return mgr
			},
			jobId:         1,
			expectedCount: 5,
		},
		{
			name: "single job multiple task groups",
			setupManager: func() *MockTaskGroupManager {
				mgr := NewMockTaskGroupManager()
				mgr.AddTestTaskGroup("1_1_func1_field1", 1, 3)
				mgr.AddTestTaskGroup("1_1_func2_field2", 1, 7)
				return mgr
			},
			jobId:         1,
			expectedCount: 10,
		},
		{
			name: "multiple jobs",
			setupManager: func() *MockTaskGroupManager {
				mgr := NewMockTaskGroupManager()
				mgr.AddTestTaskGroup("1_1_func1_field1", 1, 5)
				mgr.AddTestTaskGroup("2_1_func1_field1", 2, 10)
				return mgr
			},
			jobId:         1,
			expectedCount: 5,
		},
		{
			name: "job does not exist",
			setupManager: func() *MockTaskGroupManager {
				mgr := NewMockTaskGroupManager()
				mgr.AddTestTaskGroup("1_1_func1_field1", 1, 5)
				return mgr
			},
			jobId:         999,
			expectedCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create test processor
			config := &configuration.EnvConfig{
				Variables: &configuration.Config{
					MaxConcurrentJobTasks:   10,
					MaxConcurrentTotalTasks: 30,
				},
			}

			mockMgr := tt.setupManager()

			processor := &ApproachDataIOProcessor{
				taskGroupManagers: map[string]inter.TaskGroupManager{
					"dpilot": mockMgr,
					"dify":   NewMockTaskGroupManager(),
					"n8n":    NewMockTaskGroupManager(),
				},
				config: config,
			}

			result := processor.getJobProcessingTaskCount(tt.jobId)
			if result != tt.expectedCount {
				t.Errorf("getJobProcessingTaskCount(%d) = %d, want %d", tt.jobId, result, tt.expectedCount)
			}
		})
	}
}

func TestApproachDataIOProcessor_getTotalProcessingTaskCount(t *testing.T) {
	tests := []struct {
		name          string
		setupManagers func() map[string]inter.TaskGroupManager
		expectedCount int64
	}{
		{
			name: "no task groups",
			setupManagers: func() map[string]inter.TaskGroupManager {
				return map[string]inter.TaskGroupManager{
					"dpilot": NewMockTaskGroupManager(),
					"dify":   NewMockTaskGroupManager(),
					"n8n":    NewMockTaskGroupManager(),
				}
			},
			expectedCount: 0,
		},
		{
			name: "single platform has task groups",
			setupManagers: func() map[string]inter.TaskGroupManager {
				dpilotMgr := NewMockTaskGroupManager()
				dpilotMgr.AddTestTaskGroup("1_1_func1_field1", 1, 5)
				dpilotMgr.AddTestTaskGroup("1_2_func1_field1", 1, 10)

				return map[string]inter.TaskGroupManager{
					"dpilot": dpilotMgr,
					"dify":   NewMockTaskGroupManager(),
					"n8n":    NewMockTaskGroupManager(),
				}
			},
			expectedCount: 15,
		},
		{
			name: "multiple platforms have task groups",
			setupManagers: func() map[string]inter.TaskGroupManager {
				dpilotMgr := NewMockTaskGroupManager()
				dpilotMgr.AddTestTaskGroup("1_1_func1_field1", 1, 5)

				difyMgr := NewMockTaskGroupManager()
				difyMgr.AddTestTaskGroup("2_1_func1_field1", 2, 10)

				n8nMgr := NewMockTaskGroupManager()
				n8nMgr.AddTestTaskGroup("3_1_func1_field1", 3, 15)

				return map[string]inter.TaskGroupManager{
					"dpilot": dpilotMgr,
					"dify":   difyMgr,
					"n8n":    n8nMgr,
				}
			},
			expectedCount: 30,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &configuration.EnvConfig{
				Variables: &configuration.Config{
					MaxConcurrentJobTasks:   10,
					MaxConcurrentTotalTasks: 30,
				},
			}

			processor := &ApproachDataIOProcessor{
				taskGroupManagers: tt.setupManagers(),
				config:            config,
			}

			result := processor.getTotalProcessingTaskCount()
			if result != tt.expectedCount {
				t.Errorf("getTotalProcessingTaskCount() = %d, want %d", result, tt.expectedCount)
			}
		})
	}
}

func TestApproachDataIOProcessor_getTaskGroupId(t *testing.T) {
	tests := []struct {
		name         string
		jobId        int
		projectionId int
		funcName     string
		fieldName    string
		expected     string
	}{
		{
			name:         "simple parameters",
			jobId:        1,
			projectionId: 2,
			funcName:     "test_func",
			fieldName:    "test_field",
			expected:     "1_2_test_func_test_field",
		},
		{
			name:         "function name with underscores",
			jobId:        100,
			projectionId: 200,
			funcName:     "my_complex_func",
			fieldName:    "my_field",
			expected:     "100_200_my_complex_func_my_field",
		},
	}

	processor := &ApproachDataIOProcessor{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := processor.getTaskGroupId(tt.jobId, tt.projectionId, tt.funcName, tt.fieldName)
			if result != tt.expected {
				t.Errorf("getTaskGroupId(%d, %d, %q, %q) = %q, want %q",
					tt.jobId, tt.projectionId, tt.funcName, tt.fieldName, result, tt.expected)
			}
		})
	}
}

func TestApproachDataIOProcessor_getDataId(t *testing.T) {
	tests := []struct {
		name         string
		jobId        int
		projectionId int
		expected     string
	}{
		{
			name:         "simple parameters",
			jobId:        1,
			projectionId: 2,
			expected:     "1_2",
		},
		{
			name:         "large values",
			jobId:        999,
			projectionId: 888,
			expected:     "999_888",
		},
	}

	processor := &ApproachDataIOProcessor{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := processor.getDataId(tt.jobId, tt.projectionId)
			if result != tt.expected {
				t.Errorf("getDataId(%d, %d) = %q, want %q",
					tt.jobId, tt.projectionId, result, tt.expected)
			}
		})
	}
}

func TestApproachDataIOProcessor_getProjectionIdKey(t *testing.T) {
	tests := []struct {
		name         string
		jobId        int
		projectionId int
		expected     string
	}{
		{
			name:         "simple parameters",
			jobId:        1,
			projectionId: 2,
			expected:     "1_2",
		},
		{
			name:         "large values",
			jobId:        999,
			projectionId: 888,
			expected:     "999_888",
		},
	}

	processor := &ApproachDataIOProcessor{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := processor.getProjectionIdKey(tt.jobId, tt.projectionId)
			if result != tt.expected {
				t.Errorf("getProjectionIdKey(%d, %d) = %q, want %q",
					tt.jobId, tt.projectionId, result, tt.expected)
			}
		})
	}
}

func TestApproachDataIOProcessor_parseProjectionId(t *testing.T) {
	tests := []struct {
		name     string
		groupId  string
		expected int
	}{
		{
			name:     "valid groupId",
			groupId:  "1_2_test_func_test_field",
			expected: 2,
		},
		{
			name:     "invalid groupId - too short",
			groupId:  "1",
			expected: -1,
		},
		{
			name:     "invalid groupId - non-numeric",
			groupId:  "1_abc_test_func_test_field",
			expected: -1,
		},
	}

	processor := &ApproachDataIOProcessor{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := processor.parseProjectionId(tt.groupId)
			if result != tt.expected {
				t.Errorf("parseProjectionId(%q) = %d, want %d",
					tt.groupId, result, tt.expected)
			}
		})
	}
}

func TestApproachDataIOProcessor_parseJobExecId(t *testing.T) {
	tests := []struct {
		name     string
		groupId  string
		expected string
	}{
		{
			name:     "valid groupId",
			groupId:  "1_2_test_func_test_field",
			expected: "1_2",
		},
		{
			name:     "invalid groupId - too short",
			groupId:  "1",
			expected: "1",
		},
	}

	processor := &ApproachDataIOProcessor{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := processor.parseJobExecId(tt.groupId)
			if result != tt.expected {
				t.Errorf("parseJobExecId(%q) = %q, want %q",
					tt.groupId, result, tt.expected)
			}
		})
	}
}

func TestApproachDataIOProcessor_parseProjectionIdKey(t *testing.T) {
	tests := []struct {
		name     string
		groupId  string
		expected string
	}{
		{
			name:     "valid groupId",
			groupId:  "1_2_test_func_test_field",
			expected: "1_2",
		},
		{
			name:     "invalid groupId - too short",
			groupId:  "1",
			expected: "",
		},
	}

	processor := &ApproachDataIOProcessor{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := processor.parseProjectionIdKey(tt.groupId)
			if result != tt.expected {
				t.Errorf("parseProjectionIdKey(%q) = %q, want %q",
					tt.groupId, result, tt.expected)
			}
		})
	}
}