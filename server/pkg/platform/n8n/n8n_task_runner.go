package n8n

import (
	"context"

	"k8s.io/klog/v2"
)

type N8NTaskRunner struct {
	groupId     string
	url         string
	taskId      int64
	inputs      map[string]any
	callback    N8NWorkflowPostRun
	platformURL string
}

func NewN8NTaskRunner(
	groupId, url string,
	taskId int64,
	inputs map[string]any,
	callback N8NWorkflowPostRun,
	platformURL string) *N8NTaskRunner {
	return &N8NTaskRunner{
		groupId:     groupId,
		url:         url,
		taskId:      taskId,
		inputs:      inputs,
		callback:    callback,
		platformURL: platformURL,
	}
}

func (m *N8NTaskRunner) Run() {
	n8nClient := NewClient(&Config{
		BaseURL: m.platformURL,
	})
	result, err := n8nClient.ExecuteWorkflow(
		context.Background(),
		m.url,
		m.inputs,
	)
	if err != nil {
		klog.Warningf("RunTaskFailed GroupId:%s TaskId:%d Url:%s Error:%s", m.groupId, m.taskId, m.url, err)
	}
	m.callback.WorkflowPostRun(m.groupId, m.taskId, result, err)
}
