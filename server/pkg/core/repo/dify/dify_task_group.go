package dify

import (
	"math"
	"sync"

	"github.com/sohu-mptc/dpilot/server/pkg/core/repo/inter"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/data/datamodel"
	"k8s.io/klog/v2"
)

type DifyTaskGroup struct {
	jobId     int
	groupId   string
	appId     string
	apiKey    string
	fieldName string
	taskMap   map[int64]*DifyTask

	sync.Mutex
}

func NewDifyTaskGroup(
	jobId int,
	groupId,
	appId,
	apiKey,
	fieldName string,
) *DifyTaskGroup {
	return &DifyTaskGroup{
		jobId:     jobId,
		groupId:   groupId,
		appId:     appId,
		apiKey:    apiKey,
		fieldName: fieldName,
		taskMap:   make(map[int64]*DifyTask),
	}
}

func (m *DifyTaskGroup) AddTask(taskId int64, dataRecord *datamodel.DataRecord) {
	m.Lock()
	defer m.Unlock()
	if _, exists := m.taskMap[taskId]; !exists {
		m.taskMap[taskId] = NewDifyTask(m.groupId, m.appId, m.apiKey, taskId, dataRecord)
		klog.InfoS("DifyTaskGroup::AddTaskDone", "GroupId", m.groupId, "TaskId", taskId, "DataRecord", dataRecord)
		return
	}
	klog.InfoS("DifyTaskGroup::AddTaskIgnored", "JobId", m.groupId, "TaskId", taskId, "DataRecord", dataRecord)
}

func (m *DifyTaskGroup) GetTask(taskId int64) interface{} {
	m.Lock()
	defer m.Unlock()
	if task, exists := m.taskMap[taskId]; exists {
		return task
	}
	return nil
}

func (m *DifyTaskGroup) RemoveTask(taskId int64) {
	m.Lock()
	defer m.Unlock()
	delete(m.taskMap, taskId)
	klog.InfoS("RemoveTask", "JobId", m.groupId, "TaskId", taskId)
}

func (m *DifyTaskGroup) SelectOneTaskToStart() *DifyTask {
	m.Lock()
	defer m.Unlock()

	var selectedTaskId int64 = math.MaxInt64
	for _, task := range m.taskMap {
		if task.GetStage() != DifyTaskStageWait {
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
	m.switchTaskStage(task, DifyTaskStageRun)
	return task
}

func (m *DifyTaskGroup) InformTaskSuccess(taskId int64, results map[string]interface{}, err error) {
	m.Lock()
	defer m.Unlock()
	task, exists := m.taskMap[taskId]
	if !exists {
		klog.Warningf("InformTaskStop:TaskNotFound JobId:%s TaskId:%d", m.groupId, taskId)
		return
	}
	if err == nil {
		task.SetOutputs(results)
		m.switchTaskStage(task, DifyTaskStageSuccess)
	} else {
		m.switchTaskStage(task, DifyTaskStageFailed)
		klog.ErrorS(err, "InformTaskStop:Failed", "TaskId", taskId, "Error", err)
	}
}

func (m *DifyTaskGroup) InformTaskDone(taskId int64, err error) {
	m.Lock()
	defer m.Unlock()
	task, exists := m.taskMap[taskId]
	if !exists {
		klog.Warningf("InformTaskOutputDone:TaskNotFound JobId:%s TaskId:%d", m.groupId, taskId)
		return
	}
	if err == nil {
		m.switchTaskStage(task, DifyTaskStageDone)
	} else {
		m.switchTaskStage(task, DifyTaskStageFailed)
		klog.ErrorS(err, "InformTaskDone:Failed", "TaskId", taskId, "Error", err)
	}
}

func (m *DifyTaskGroup) SelectTaskToOutput() inter.TaskOutputContext {
	m.Lock()
	defer m.Unlock()

	// find the minimized one to ensure output order
	var minTaskId int64 = math.MaxInt64
	for _, task := range m.taskMap {
		if task.GetStage() != DifyTaskStageSuccess {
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

	m.switchTaskStage(task, DifyTaskStageOutput)
	return NewDifyTaskOutputContext(task)
}

func (m *DifyTaskGroup) InformTaskOutputDone(taskId int64, err error) {
	m.Lock()
	defer m.Unlock()
	task, exists := m.taskMap[taskId]
	if !exists {
		klog.Warningf("InformTaskOutputDone:TaskNotFound JobId:%s TaskId:%d", m.groupId, taskId)
		return
	}
	if err == nil {
		m.switchTaskStage(task, DifyTaskStageDone)
	} else {
		m.switchTaskStage(task, DifyTaskStageFailed)
		klog.ErrorS(err, "InformTaskOutputDone:Failed", "TaskId", taskId, "Error", err)
	}
}

func (m *DifyTaskGroup) RecycleObsoleteTasks() {
	m.Lock()
	defer m.Unlock()
	toDelete := make([]int64, 0)
	for _, task := range m.taskMap {
		stage := task.GetStage()
		if stage == DifyTaskStageDone || stage == DifyTaskStageFailed {
			toDelete = append(toDelete, task.TaskId)
		}
	}
	for _, taskId := range toDelete {
		delete(m.taskMap, taskId)
		klog.InfoS("DPilotTaskGroup::RemoveTaskDone", "JobId", m.groupId, "TaskId", taskId)
	}
}

func (m *DifyTaskGroup) switchTaskStage(task *DifyTask, nextStage DifyTaskStage) {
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

func (m *DifyTaskGroup) GetFieldName() string {
	m.Lock()
	defer m.Unlock()
	return m.fieldName
}

// GetProcessingTaskCount returns the count of tasks in processing state (Wait, Run)
func (m *DifyTaskGroup) GetProcessingTaskCount() int64 {
	m.Lock()
	defer m.Unlock()
	var count int64 = 0
	for _, task := range m.taskMap {
		stage := task.GetStage()
		if stage == DifyTaskStageWait || stage == DifyTaskStageRun {
			count++
		}
	}
	return count
}

// GetCompletedTaskCount returns the count of tasks that have completed (Done or Failed)
func (m *DifyTaskGroup) GetCompletedTaskCount() int64 {
	m.Lock()
	defer m.Unlock()
	var count int64 = 0
	for _, task := range m.taskMap {
		stage := task.GetStage()
		if stage == DifyTaskStageDone || stage == DifyTaskStageFailed {
			count++
		}
	}
	return count
}

// GetSuccessTaskCount returns the count of tasks that have completed successfully (Done)
func (m *DifyTaskGroup) GetSuccessTaskCount() int64 {
	m.Lock()
	defer m.Unlock()
	var count int64 = 0
	for _, task := range m.taskMap {
		stage := task.GetStage()
		if stage == DifyTaskStageDone {
			count++
		}
	}
	return count
}

// GetFailedTaskCount returns the count of tasks that have failed
func (m *DifyTaskGroup) GetFailedTaskCount() int64 {
	m.Lock()
	defer m.Unlock()
	var count int64 = 0
	for _, task := range m.taskMap {
		stage := task.GetStage()
		if stage == DifyTaskStageFailed {
			count++
		}
	}
	return count
}
