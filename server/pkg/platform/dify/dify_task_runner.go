package dify

import (
	dify_builtin_agent2 "github.com/sohu-mptc/dpilot/server/pkg/platform/dify/dify-builtin-agent"
	"github.com/sohu-mptc/dpilot/server/pkg/platform/dify/types"
)

type DifyTaskRunner struct {
	groupId     string
	apiKey      string
	taskId      int64
	inputs      map[string]any
	callback    dify_builtin_agent2.DifyBuiltinWorkflowPostRun
	platformURL string
}

func NewDifyTaskRunner(
	groupId, apiKey string,
	taskId int64,
	inputs map[string]any,
	callback dify_builtin_agent2.DifyBuiltinWorkflowPostRun,
	platformURL string) *DifyTaskRunner {
	return &DifyTaskRunner{
		groupId:     groupId,
		apiKey:      apiKey,
		taskId:      taskId,
		inputs:      inputs,
		callback:    callback,
		platformURL: platformURL,
	}
}

func (m *DifyTaskRunner) Run() {
	taskContext := types.DifyBuiltinTaskRunContext{
		JobId:       m.groupId,
		ApiKey:      m.apiKey,
		TaskId:      m.taskId,
		Inputs:      m.inputs,
		PlatformURL: m.platformURL,
	}
	runner := dify_builtin_agent2.NewDifyBuiltinWorkflowRunner(&taskContext, m.callback)
	runner.Run()
}
