package dify_builtin_agent

import (
	"github.com/sohu-mptc/dpilot/server/pkg/platform/dify/types"
	"github.com/sohu-mptc/dpilot/server/pkg/utils/taskrunner"
	"k8s.io/klog/v2"
)

type DifyBuiltinAgent struct {
	taskRunner *taskrunner.TaskRunner
}

func NewDifyBuiltinAgent(maxConcurrentCount int) *DifyBuiltinAgent {
	return &DifyBuiltinAgent{
		taskRunner: taskrunner.NewTaskRunner("DifyBuiltinAgent", maxConcurrentCount),
	}
}

func (m *DifyBuiltinAgent) Start() {
	m.taskRunner.Startup()
}

func (m *DifyBuiltinAgent) Stop() {
	m.taskRunner.Shutdown()
}

func (m *DifyBuiltinAgent) AddOneTask(
	taskRunContext *types.DifyBuiltinTaskRunContext,
	callback DifyBuiltinWorkflowPostRun) {
	if taskRunContext == nil {
		return
	}
	m.taskRunner.AddTask(NewDifyBuiltinWorkflowRunner(taskRunContext, callback))
	klog.InfoS("WorkflowEngine:AddOneTask",
		"JobId", taskRunContext.JobId,
		"TaskId", taskRunContext.TaskId)
}

func (m *DifyBuiltinAgent) GetTaskCount() int {
	return m.taskRunner.GetTaskCount()
}
