package n8n

import (
	"math"
	"sync"

	"github.com/sohu-mptc/dpilot/server/pkg/core/repo/inter"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/data/datamodel"
	"k8s.io/klog/v2"
)

type N8NTaskGroup struct {
	jobId     int
	groupId   string
	appId     string
	fieldName string
	taskMap   map[int64]*N8NTask

	sync.Mutex
}

func NewN8NTaskGroup(
	jobId int,
	groupId,
	appId,
	fieldName string,
) *N8NTaskGroup {
	return &N8NTaskGroup{
		jobId:     jobId,
		groupId:   groupId,
		appId:     appId,
		fieldName: fieldName,
		taskMap:   make(map[int64]*N8NTask),
	}
}

func (m *N8NTaskGroup) AddTask(taskId int64, dataRecord *datamodel.DataRecord) {
	m.Lock()
	defer m.Unlock()
	if _, exists := m.taskMap[taskId]; !exists {
		m.taskMap[taskId] = NewN8NTask(m.groupId, m.appId, taskId, dataRecord)
		klog.InfoS("N8NTaskGroup::AddTaskDone", "GroupId", m.groupId, "TaskId", taskId, "DataRecord", dataRecord)
		return
	}
	klog.InfoS("N8NTaskGroup::AddTaskIgnored", "JobId", m.groupId, "TaskId", taskId, "DataRecord", dataRecord)
}

func (m *N8NTaskGroup) GetTask(taskId int64) interface{} {
	m.Lock()
	defer m.Unlock()
	if task, exists := m.taskMap[taskId]; exists {
		return task
	}
	return nil
}

func (m *N8NTaskGroup) RemoveTask(taskId int64) {
	m.Lock()
	defer m.Unlock()
	delete(m.taskMap, taskId)
	klog.InfoS("RemoveTask", "JobId", m.groupId, "TaskId", taskId)
}

func (m *N8NTaskGroup) SelectOneTaskToStart() *N8NTask {
	m.Lock()
	defer m.Unlock()

	var selectedTaskId int64 = math.MaxInt64
	for _, task := range m.taskMap {
		if task.GetStage() != N8NTaskStageWait {
			continue
		}
		if selectedTaskId > task.TaskId {
			selectedTaskId = task.TaskId
		}
	}
	if selectedTaskId == math.MaxInt64 {
		return nil
	}

	task, exists := m.taskMap[selectedTaskId]
	if !exists {
		klog.ErrorS(nil, "SelectOneTaskToStartFailed",
			"JobId", m.groupId,
			"TaskIdNotFound", selectedTaskId)
		return nil
	}
	m.switchTaskStage(task, N8NTaskStageRun)
	return task
}

func (m *N8NTaskGroup) InformTaskSuccess(taskId int64, results map[string]interface{}, err error) {
	m.Lock()
	defer m.Unlock()
	task, exists := m.taskMap[taskId]
	if !exists {
		klog.Warningf("InformTaskStop:TaskNotFound JobId:%s TaskId:%d", m.groupId, taskId)
		return
	}
	if err == nil {
		task.SetOutputs(results)
		m.switchTaskStage(task, N8NTaskStageSuccess)
	} else {
		m.switchTaskStage(task, N8NTaskStageFailed)
		klog.ErrorS(err, "InformTaskStop:Failed", "TaskId", taskId, "Error", err)
	}
}

func (m *N8NTaskGroup) InformTaskDone(taskId int64, err error) {
	m.Lock()
	defer m.Unlock()
	task, exists := m.taskMap[taskId]
	if !exists {
		klog.Warningf("InformTaskOutputDone:TaskNotFound JobId:%s TaskId:%d", m.groupId, taskId)
		return
	}
	if err == nil {
		m.switchTaskStage(task, N8NTaskStageDone)
	} else {
		m.switchTaskStage(task, N8NTaskStageFailed)
		klog.ErrorS(err, "InformTaskDone:Failed", "TaskId", taskId, "Error", err)
	}
}

func (m *N8NTaskGroup) SelectTaskToOutput() inter.TaskOutputContext {
	m.Lock()
	defer m.Unlock()

	// find the minimized one to ensure output order
	var minTaskId int64 = math.MaxInt64
	for _, task := range m.taskMap {
		if task.GetStage() != N8NTaskStageSuccess {
			continue
		}
		if task.TaskId < minTaskId {
			minTaskId = task.TaskId
		}
	}
	if minTaskId == math.MaxInt64 {
		return nil
	}
	task, exists := m.taskMap[minTaskId]
	if !exists {
		klog.ErrorS(nil, "SelectOneTaskToOutputFailed",
			"JobId", m.groupId,
			"TaskIdNotFound", minTaskId)
		return nil
	}

	m.switchTaskStage(task, N8NTaskStageOutput)
	return NewN8NTaskOutputContext(task)
}

func (m *N8NTaskGroup) InformTaskOutputDone(taskId int64, err error) {
	m.Lock()
	defer m.Unlock()
	task, exists := m.taskMap[taskId]
	if !exists {
		klog.Warningf("InformTaskOutputDone:TaskNotFound JobId:%s TaskId:%d", m.groupId, taskId)
		return
	}
	if err == nil {
		m.switchTaskStage(task, N8NTaskStageDone)
	} else {
		m.switchTaskStage(task, N8NTaskStageFailed)
		klog.ErrorS(err, "InformTaskOutputDone:Failed", "TaskId", taskId, "Error", err)
	}
}

func (m *N8NTaskGroup) RecycleObsoleteTasks() {
	m.Lock()
	defer m.Unlock()
	toDelete := make([]int64, 0)
	for _, task := range m.taskMap {
		stage := task.GetStage()
		if stage == N8NTaskStageDone || stage == N8NTaskStageFailed {
			toDelete = append(toDelete, task.TaskId)
		}
	}
	for _, taskId := range toDelete {
		delete(m.taskMap, taskId)
		klog.InfoS("DPilotTaskGroup::RemoveTaskDone", "JobId", m.groupId, "TaskId", taskId)
	}
}

func (m *N8NTaskGroup) switchTaskStage(task *N8NTask, nextStage N8NTaskStage) {
	if task == nil {
		return
	}
	klog.InfoS("NotifyTaskStageSwitch::SwitchTaskStage",
		"JobId", m.groupId,
		"TaskId", task.TaskId,
		"From", task.GetStage(),
		"To", nextStage)
	task.SetStage(nextStage)
}

func (m *N8NTaskGroup) GetFieldName() string {
	m.Lock()
	defer m.Unlock()
	return m.fieldName
}

// GetProcessingTaskCount returns the count of tasks in processing state (Wait, Run)
func (m *N8NTaskGroup) GetProcessingTaskCount() int64 {
	m.Lock()
	defer m.Unlock()
	var count int64 = 0
	for _, task := range m.taskMap {
		stage := task.GetStage()
		if stage == N8NTaskStageWait || stage == N8NTaskStageRun {
			count++
		}
	}
	return count
}

// GetCompletedTaskCount returns the count of tasks that have completed (Done or Failed)
func (m *N8NTaskGroup) GetCompletedTaskCount() int64 {
	m.Lock()
	defer m.Unlock()
	var count int64 = 0
	for _, task := range m.taskMap {
		stage := task.GetStage()
		if stage == N8NTaskStageDone || stage == N8NTaskStageFailed {
			count++
		}
	}
	return count
}

// GetSuccessTaskCount returns the count of tasks that have completed successfully (Done)
func (m *N8NTaskGroup) GetSuccessTaskCount() int64 {
	m.Lock()
	defer m.Unlock()
	var count int64 = 0
	for _, task := range m.taskMap {
		stage := task.GetStage()
		if stage == N8NTaskStageDone {
			count++
		}
	}
	return count
}

// GetFailedTaskCount returns the count of tasks that have failed
func (m *N8NTaskGroup) GetFailedTaskCount() int64 {
	m.Lock()
	defer m.Unlock()
	var count int64 = 0
	for _, task := range m.taskMap {
		stage := task.GetStage()
		if stage == N8NTaskStageFailed {
			count++
		}
	}
	return count
}
