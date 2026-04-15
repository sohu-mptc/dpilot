package types

// DifyBuiltinTaskRunContext -
type DifyBuiltinTaskRunContext struct {
	JobId       string
	ApiKey      string
	TaskId      int64
	Inputs      map[string]any
	PlatformURL string
}

func NewDifyBuiltinTaskRunContext(
	jobId string,
	apiKey string,
	taskId int64,
	inputs map[string]any,
	platformURL string) *DifyBuiltinTaskRunContext {
	return &DifyBuiltinTaskRunContext{
		JobId:       jobId,
		ApiKey:      apiKey,
		TaskId:      taskId,
		Inputs:      inputs,
		PlatformURL: platformURL,
	}
}
