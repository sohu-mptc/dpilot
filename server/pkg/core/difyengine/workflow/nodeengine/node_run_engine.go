package nodeengine

import (
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/base"
	"github.com/sohu-mptc/dpilot/server/pkg/utils/taskrunner"
	"k8s.io/klog/v2"
)

type NodeRunEngine struct {
	name       string
	taskRunner *taskrunner.TaskRunner
}

func NewNodeRunEngine(name string, maxConcurrentCount int) *NodeRunEngine {
	return &NodeRunEngine{
		name:       name,
		taskRunner: taskrunner.NewTaskRunner(name, maxConcurrentCount),
	}
}

func (m *NodeRunEngine) Start() {
	m.taskRunner.Startup()
}

func (m *NodeRunEngine) AddOneTask(jobId string, taskId int64, node base.BaseNode, postRunner WorkflowPostRun) {
	if node == nil {
		klog.ErrorS(nil, "NodeRunEngine:AddOneTask:EmptyNode", "jobId", jobId, "taskId", taskId)
		return
	}
	m.taskRunner.AddTask(NewNodeRunner(jobId, taskId, node, postRunner))
	klog.InfoS("NodeRunEngine:AddOneTask",
		"NodeId", node.GetId(),
		"NodeType", node.GetNodeType().String(),
		"taskId", taskId)
}

func (m *NodeRunEngine) GetTaskCount() int {
	return m.taskRunner.GetTaskCount()
}
