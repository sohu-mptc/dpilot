package n8n

import (
	"github.com/sohu-mptc/dpilot/server/pkg/utils/taskrunner"
)

type N8NTaskEngine struct {
	name       string
	taskRunner *taskrunner.TaskRunner
}

func NewN8NEngine(name string, maxConcurrentCount int) *N8NTaskEngine {
	return &N8NTaskEngine{
		name:       name,
		taskRunner: taskrunner.NewTaskRunner(name, maxConcurrentCount),
	}
}

func (m *N8NTaskEngine) Start() {
	m.taskRunner.Startup()
}

func (m *N8NTaskEngine) AddOneTask(
	groupId string, url string, taskId int64, inputs map[string]any, callback N8NWorkflowPostRun, platformURL string) {
	m.taskRunner.AddTask(NewN8NTaskRunner(groupId, url, taskId, inputs, callback, platformURL))
}
