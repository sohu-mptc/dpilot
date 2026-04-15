package dpilot

// DPilotTaskOutputContext -
type DPilotTaskOutputContext struct {
	JobId   string
	AppId   string
	TaskId  int64
	Outputs map[string]interface{}
	Message string
}

func NewDPilotTaskOutputContext(
	jobId string,
	appId string,
	taskId int64,
	outputs map[string]interface{},
	message string) *DPilotTaskOutputContext {
	return &DPilotTaskOutputContext{
		JobId:   jobId,
		AppId:   appId,
		TaskId:  taskId,
		Outputs: outputs,
		Message: message,
	}
}

func (m *DPilotTaskOutputContext) GetOutputs() interface{} {
	const errKey = "dp_error"
	if m.Outputs == nil || len(m.Outputs) == 0 {
		if len(m.Message) > 0 {
			return map[string]interface{}{
				errKey: m.Message,
			}
		} else {
			return map[string]interface{}{
				errKey: " ",
			}
		}
	}
	m.Outputs["app_id"] = m.AppId // default output
	return m.Outputs
}

func (m *DPilotTaskOutputContext) GetOutputValue() any {
	if m.Outputs == nil || len(m.Outputs) == 0 {
		return nil
	}
	for k, v := range m.Outputs {
		if k == "app_id" || k == "workflow_run_id" {
			continue
		}
		return v
	}
	return nil
}

func (m *DPilotTaskOutputContext) GetTaskId() int64 {
	return m.TaskId
}
