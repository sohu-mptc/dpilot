package n8n

type N8NTaskRunContext struct {
	JobId  string
	TaskId int64
	Inputs map[string]any
}

func NewN8NTaskRunContext(
	jobId string,
	taskId int64,
	inputs map[string]any) *N8NTaskRunContext {
	return &N8NTaskRunContext{
		JobId:  jobId,
		TaskId: taskId,
		Inputs: inputs,
	}
}
