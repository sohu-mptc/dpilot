package n8n

type N8NWorkflowPostRun interface {
	WorkflowPostRun(jobId string, taskId int64, results map[string]any, err error)
}
