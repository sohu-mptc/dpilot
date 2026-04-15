package dify_builtin_agent

type DifyBuiltinWorkflowPostRun interface {
	WorkflowPostRun(jobId string, taskId int64, results map[string]interface{}, err error)
}
