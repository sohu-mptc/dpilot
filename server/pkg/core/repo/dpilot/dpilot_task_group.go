package dpilot

import (
	"errors"
	"math"
	"sync"

	"github.com/sohu-mptc/dpilot/server/cmd/dpilot/app/configuration"
	constant2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
	difymodels2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/base"
	"github.com/sohu-mptc/dpilot/server/pkg/core/repo/inter"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/data/datamodel"
	"k8s.io/klog/v2"
)

type DPilotTaskGroup struct {
	jobId             int
	groupId           string
	appId             string
	apiKey            string
	fieldName         string
	taskMap           map[int64]*DPilotTask
	workflow          *difymodels2.Workflow
	providerModels    []*difymodels2.ProviderModel
	nodeFailedCounter map[int64]int
	jobPriority       int
	variable          *configuration.Config

	sync.Mutex
}

func NewDPilotTaskGroup(
	jobId int,
	groupId,
	appId,
	apiKey string,
	fieldName string,
	variable *configuration.Config,
	workflow *difymodels2.Workflow,
	providerModels []*difymodels2.ProviderModel) *DPilotTaskGroup {
	return &DPilotTaskGroup{
		jobId:             jobId,
		groupId:           groupId,
		appId:             appId,
		apiKey:            apiKey,
		fieldName:         fieldName,
		workflow:          workflow,
		providerModels:    providerModels,
		jobPriority:       1,
		taskMap:           make(map[int64]*DPilotTask),
		nodeFailedCounter: make(map[int64]int),
		variable:          variable,
	}
}

func (m *DPilotTaskGroup) GetTaskCount() int64 {
	m.Lock()
	defer m.Unlock()
	var total int64 = 0
	for _, task := range m.taskMap {
		stage := task.GetStage()
		if stage != DPilotTaskStageDone &&
			stage != DPilotTaskStageFailed {
			total += 1
		}
	}
	return total
}

func (m *DPilotTaskGroup) GetTaskIds() []int64 {
	var taskIds = make([]int64, 0)
	m.Lock()
	defer m.Unlock()
	for taskId := range m.taskMap {
		taskIds = append(taskIds, taskId)
	}
	return taskIds
}

func (m *DPilotTaskGroup) AddTask(taskId int64, dataRecord *datamodel.DataRecord) {
	m.Lock()
	defer m.Unlock()
	if _, exists := m.taskMap[taskId]; !exists {
		m.taskMap[taskId] = NewDPilotTask(m.groupId, m.appId, m.apiKey, taskId, dataRecord, m.variable, m.workflow, m.providerModels)
		klog.InfoS("DPilotTaskGroup::AddTaskDone", "JobId", m.groupId, "TaskId", taskId, "DataRecord", dataRecord)
		return
	}
	klog.InfoS("DPilotTaskGroup::AddTaskIgnored", "JobId", m.groupId, "TaskId", taskId, "DataRecord", dataRecord)
}

func (m *DPilotTaskGroup) GetTask(taskId int64) interface{} {
	m.Lock()
	defer m.Unlock()
	if task, exists := m.taskMap[taskId]; exists {
		return task
	}
	return nil
}

func (m *DPilotTaskGroup) CheckWorkflow(workflow *difymodels2.Workflow) {
	oldVersion := m.workflow.Version
	if oldVersion != workflow.Version {
		m.workflow = workflow
		klog.InfoS("DPilotTaskGroup::UpdateWorkflow", "JobId", m.groupId, "WorkflowVersion from: ", oldVersion, " to: ", workflow.Version)
	}
}

func (m *DPilotTaskGroup) RemoveTask(taskId int64) {
	m.Lock()
	defer m.Unlock()
	delete(m.taskMap, taskId)
	klog.InfoS("RemoveTask", "JobId", m.groupId, "TaskId", taskId)
}

func (m *DPilotTaskGroup) SelectNodeToStart(nodeType constant2.NodeType) (taskId int64, node base.BaseNode) {
	m.Lock()
	defer m.Unlock()

	var selectedTaskId int64 = math.MaxInt64
	for _, task := range m.taskMap {
		if task.GetStage() != DPilotTaskStageWait {
			continue
		}
		if task.GetNodeType() != nodeType {
			continue
		}
		if selectedTaskId > task.TaskId {
			selectedTaskId = task.TaskId
		}
	}
	if selectedTaskId == math.MaxInt64 {
		return -1, nil
	}

	task, exists := m.taskMap[selectedTaskId]
	if !exists {
		klog.ErrorS(nil, "SelectOneTaskToStartFailed",
			"JobId", m.groupId,
			"TaskIdNotFound", selectedTaskId)
		return -1, nil
	}
	targetNode := task.GetNextNodeToRun()
	klog.InfoS("DPilotTaskGroup:NodeStart",
		"JobId", m.groupId,
		"TaskId", task.TaskId,
		"AppId", m.appId,
		"NodeId", targetNode.GetId(),
		"NodeType", targetNode.GetNodeType().String())

	m.switchTaskStage(task, DPilotTaskStageRun)

	return task.TaskId, task.GetNextNodeToRun()
}

func (m *DPilotTaskGroup) InformNodeStop(taskId int64, node base.BaseNode) {
	klog.InfoS("DPilotTaskGroup:NodeStop",
		"JobId", m.groupId,
		"TaskId", taskId,
		"AppId", m.appId,
		"NodeId", node.GetId(),
		"NodeType", node.GetNodeType().String())
	m.Lock()
	defer m.Unlock()
	task, exists := m.taskMap[taskId]
	if !exists {
		klog.Warningf("InformNodeStop:TaskNotFound JobId:%s TaskId:%d", m.groupId, taskId)
		return
	}

	// LOG: Check if current node succeeded
	graphContext := task.GraphContext
	nodeExec, found := graphContext.NodeExecMaps[node.GetId()]
	if !found {
		klog.ErrorS(
			errors.New("GraphNodeExecutionNotExists"),
			"DPilotTaskGroup:InformNodeStop",
			"JobId", m.groupId,
			"TaskId", taskId,
			"AppId", m.appId,
			"NodeId", node.GetId(),
			"NodeType", node.GetNodeType().String(),
			"NodeTitle", node.GetTitle())
		return
	}
	defer func() {
		klog.InfoS("DPilotTaskGroup:InformNodeStop",
			"JobId", m.groupId,
			"TaskId", taskId,
			"NodeId", node.GetId(),
			"NodeType", node.GetNodeType().String(),
			"status", nodeExec.Status.String(),
			"msg", task.GetMessage())
		if nodeExec.Status == constant2.NodeExecutionFailed && nodeExec.Error != nil && !nodeExec.Error.Retryable {
			task.SetMessage(nodeExec.Error.Message)
			m.switchTaskStage(task, DPilotTaskStageFailed)
		} else if node.GetNodeType() == constant2.End {
			outputs, err := graphContext.GetWorkflowOutputs()
			task.SetOutputs(outputs)
			if err != nil {
				task.SetMessage(err.Error())
			}
			m.switchTaskStage(task, DPilotTaskStageReady)
		} else {
			m.switchTaskStage(task, DPilotTaskStageWait)
		}
	}()

	if nodeExec.Status == constant2.NodeExecutionSucceeded {
		klog.InfoS("DPilotTaskGroup:InformTaskNodeRunResultDone",
			"JobId", m.groupId,
			"TaskId", taskId,
			"NodeId", node.GetId(),
			"NodeType", node.GetNodeType().String(),
			"NodeTitle", node.GetTitle())
		graphContext.SetNodeCompleted(node.GetId())
		return
	}
	if nodeExec.Error != nil {
		task.SetMessage(nodeExec.Error.Message)
	}

	// LOG: Node execution finished, but execution failed
	// Do nothing here, not modify __lastNodeId
	klog.ErrorS(nil, "DPilotTaskGroup:InformTaskNodeRunResultFailed",
		"JobId", m.groupId,
		"TaskId", taskId,
		"NodeId", node.GetId(),
		"NodeType", node.GetNodeType().String(),
		"Status", nodeExec.Status.String())
	if failedCounter, counterFound := m.nodeFailedCounter[taskId]; counterFound {
		if failedCounter >= 3 {
			klog.ErrorS(nil, "DPilotTaskGroup:InformTaskNodeRunResultFailed:ExceedMaxRetry",
				"JobId", m.groupId,
				"TaskId", taskId,
				"NodeId", node.GetId(),
				"NodeType", node.GetNodeType().String(),
				"Status", nodeExec.Status.String())
			err := difymodels2.NewNodeRunError("ExceedMaxRetry", -1, false)
			task.SetMessage("ExceedMaxRetry")
			nodeExec.SetFailed(err.(*difymodels2.NodeRunError)) // Error of the nodeExec is not set by last layer
			return
		}
		klog.ErrorS(nil, "DPilotTaskGroup:InformTaskNodeRunResultFailed:Retry",
			"JobId", m.groupId,
			"TaskId", taskId,
			"NodeId", node.GetId(),
			"NodeType", node.GetNodeType().String(),
			"counter", failedCounter)
		m.nodeFailedCounter[taskId] = failedCounter + 1
	} else {
		klog.ErrorS(nil, "DPilotTaskGroup:InformTaskNodeRunResultFailed:Retry init",
			"JobId", m.groupId,
			"TaskId", taskId,
			"NodeId", node.GetId(),
			"NodeType", node.GetNodeType().String(),
			"counter", failedCounter)
		m.nodeFailedCounter[taskId] = 1
	}
}

func (m *DPilotTaskGroup) SelectTaskToOutput() inter.TaskOutputContext {
	m.Lock()
	defer m.Unlock()

	// find the minimized one to ensure output order
	var minTaskId int64 = math.MaxInt64
	for _, task := range m.taskMap {
		if task.GetStage() == DPilotTaskStageDone {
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
	if task.GetStage() != DPilotTaskStageReady {
		return nil
	}

	m.switchTaskStage(task, DPilotTaskStageOutput)
	return NewDPilotTaskOutputContext(m.groupId, m.appId, task.TaskId, task.GetOutputs(), task.GetMessage())
}

func (m *DPilotTaskGroup) InformTaskOutputDone(taskId int64, err error) {
	m.Lock()
	defer m.Unlock()
	task, exists := m.taskMap[taskId]
	if !exists {
		klog.Warningf("InformTaskOutputDone:TaskNotFound JobId:%s TaskId:%d", m.groupId, taskId)
		return
	}

	if task.GetStage() != DPilotTaskStageOutput {
		klog.Warningf("InformTaskOutputDone:InvalidTaskStage JobId:%s TaskId:%d Stage:%s", m.groupId, taskId, task.GetStage().String())
		return
	}

	if err == nil {
		m.switchTaskStage(task, DPilotTaskStageDone)

	} else {
		m.switchTaskStage(task, DPilotTaskStageFailed)
		klog.ErrorS(err, "InformTaskOutputDone:Failed", "TaskId", taskId, "Error", err)
	}
}

func (m *DPilotTaskGroup) RecycleObsoleteTasks() {
	m.Lock()
	defer m.Unlock()
	toDelete := make([]int64, 0)
	for _, task := range m.taskMap {
		stage := task.GetStage()
		if stage == DPilotTaskStageDone || stage == DPilotTaskStageFailed {
			toDelete = append(toDelete, task.TaskId)
		}
	}
	for _, taskId := range toDelete {
		delete(m.taskMap, taskId)
		klog.InfoS("DPilotTaskGroup::RemoveTaskDone", "JobId", m.groupId, "TaskId", taskId)
	}
}

func (m *DPilotTaskGroup) SetPriority(priority int) {
	m.Lock()
	defer m.Unlock()
	if m.jobPriority != priority {
		klog.InfoS("DPilotTaskGroup::SetPriority", "JobId", m.groupId, "oldPriority", m.jobPriority, "newPriority", priority)
		m.jobPriority = priority
	}
}

func (m *DPilotTaskGroup) GetPriority() int {
	m.Lock()
	defer m.Unlock()
	return m.jobPriority
}

func (m *DPilotTaskGroup) switchTaskStage(task *DPilotTask, nextStage DPilotTaskStage) {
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

func (m *DPilotTaskGroup) GetFieldName() string {
	m.Lock()
	defer m.Unlock()
	return m.fieldName
}

// GetProcessingTaskCount returns the count of tasks in processing state (Wait, Run)
func (m *DPilotTaskGroup) GetProcessingTaskCount() int64 {
	m.Lock()
	defer m.Unlock()
	var count int64 = 0
	for _, task := range m.taskMap {
		stage := task.GetStage()
		if stage == DPilotTaskStageWait || stage == DPilotTaskStageRun {
			count++
		}
	}
	return count
}

// GetCompletedTaskCount returns the count of tasks that have completed (Done or Failed)
func (m *DPilotTaskGroup) GetCompletedTaskCount() int64 {
	m.Lock()
	defer m.Unlock()
	var count int64 = 0
	for _, task := range m.taskMap {
		stage := task.GetStage()
		if stage == DPilotTaskStageDone || stage == DPilotTaskStageFailed {
			count++
		}
	}
	return count
}

// GetSuccessTaskCount returns the count of tasks that have completed successfully (Done)
func (m *DPilotTaskGroup) GetSuccessTaskCount() int64 {
	m.Lock()
	defer m.Unlock()
	var count int64 = 0
	for _, task := range m.taskMap {
		stage := task.GetStage()
		if stage == DPilotTaskStageDone {
			count++
		}
	}
	return count
}

// GetFailedTaskCount returns the count of tasks that have failed
func (m *DPilotTaskGroup) GetFailedTaskCount() int64 {
	m.Lock()
	defer m.Unlock()
	var count int64 = 0
	for _, task := range m.taskMap {
		stage := task.GetStage()
		if stage == DPilotTaskStageFailed {
			count++
		}
	}
	return count
}