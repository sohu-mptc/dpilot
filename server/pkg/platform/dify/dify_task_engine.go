package dify

import (
	"github.com/sohu-mptc/dpilot/server/pkg/platform/dify/dify-builtin-agent"
	"github.com/sohu-mptc/dpilot/server/pkg/utils/taskrunner"
)

type DifyTaskEngine struct {
	name       string
	taskRunner *taskrunner.TaskRunner
}

func NewDifyEngine(name string, maxConcurrentCount int) *DifyTaskEngine {
	return &DifyTaskEngine{
		name:       name,
		taskRunner: taskrunner.NewTaskRunner(name, maxConcurrentCount),
	}
}

func (m *DifyTaskEngine) Start() {
	m.taskRunner.Startup()
}

func (m *DifyTaskEngine) AddOneTask(
	groupId string, apiKey string, taskId int64, inputs map[string]any, callback dify_builtin_agent.DifyBuiltinWorkflowPostRun, platformURL string) {
	m.taskRunner.AddTask(NewDifyTaskRunner(groupId, apiKey, taskId, inputs, callback, platformURL))
}
