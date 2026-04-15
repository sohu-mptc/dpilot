package n8n

import (
	"sync"

	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/data/datamodel"
)

type N8NTaskStage int

const (
	N8NTaskStageWait N8NTaskStage = iota
	N8NTaskStageRun
	N8NTaskStageSuccess
	N8NTaskStageOutput
	N8NTaskStageDone
	N8NTaskStageFailed
)

func (m N8NTaskStage) String() string {
	switch m {
	case N8NTaskStageWait:
		return "Wait"
	case N8NTaskStageRun:
		return "Run"
	case N8NTaskStageSuccess:
		return "Success"
	case N8NTaskStageOutput:
		return "Output"
	case N8NTaskStageDone:
		return "Done"
	case N8NTaskStageFailed:
		return "Failed"
	default:
		return "Unknown"
	}
}

type N8NTask struct {
	JobId string
	AppId string

	TaskId     int64
	DataRecord *datamodel.DataRecord

	outputs map[string]any
	stage   N8NTaskStage
	sync.Mutex
}

func NewN8NTask(
	jobId,
	appId string,
	taskId int64,
	dataRecord *datamodel.DataRecord) *N8NTask {
	return &N8NTask{
		JobId:      jobId,
		AppId:      appId,
		TaskId:     taskId,
		DataRecord: dataRecord,
		outputs:    make(map[string]any),
		stage:      N8NTaskStageWait,
	}
}

func (m *N8NTask) GetStage() N8NTaskStage {
	m.Lock()
	defer m.Unlock()
	return m.stage
}

func (m *N8NTask) SetStage(stage N8NTaskStage) {
	m.Lock()
	defer m.Unlock()
	m.stage = stage
}

func (m *N8NTask) GetInputs() map[string]interface{} {
	m.Lock()
	defer m.Unlock()
	return m.DataRecord.Inputs
}

func (m *N8NTask) GetOutputs() map[string]interface{} {
	m.Lock()
	defer m.Unlock()
	return m.outputs
}

func (m *N8NTask) SetOutputs(outputs map[string]any) {
	m.Lock()
	defer m.Unlock()
	m.outputs = outputs
}

func (m *N8NTask) GetOutputValue() interface{} {
	m.Lock()
	defer m.Unlock()
	if m.outputs == nil || len(m.outputs) == 0 {
		return nil
	}
	for _, v := range m.outputs {
		return v
	}
	return nil
}
