package dify

import (
	"sync"

	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/data/datamodel"
)

type DifyTaskStage int

const (
	DifyTaskStageWait DifyTaskStage = iota
	DifyTaskStageRun
	DifyTaskStageSuccess
	DifyTaskStageOutput
	DifyTaskStageDone
	DifyTaskStageFailed
)

func (m DifyTaskStage) String() string {
	switch m {
	case DifyTaskStageWait:
		return "Wait"
	case DifyTaskStageRun:
		return "Run"
	case DifyTaskStageSuccess:
		return "Success"
	case DifyTaskStageOutput:
		return "Output"
	case DifyTaskStageDone:
		return "Done"
	case DifyTaskStageFailed:
		return "Failed"
	default:
		return "Unknown"
	}
}

type DifyTask struct {
	JobId  string
	AppId  string
	ApiKey string

	TaskId     int64
	DataRecord *datamodel.DataRecord

	outputs map[string]any
	stage   DifyTaskStage
	sync.Mutex
}

func NewDifyTask(
	jobId,
	appId,
	apiKey string,
	taskId int64,
	dataRecord *datamodel.DataRecord) *DifyTask {
	return &DifyTask{
		JobId:      jobId,
		AppId:      appId,
		ApiKey:     apiKey,
		TaskId:     taskId,
		DataRecord: dataRecord,
		outputs:    make(map[string]any),
		stage:      DifyTaskStageWait,
	}
}

func (m *DifyTask) GetStage() DifyTaskStage {
	m.Lock()
	defer m.Unlock()
	return m.stage
}

func (m *DifyTask) SetStage(stage DifyTaskStage) {
	m.Lock()
	defer m.Unlock()
	m.stage = stage
}

func (m *DifyTask) GetInputs() map[string]interface{} {
	m.Lock()
	defer m.Unlock()
	return m.DataRecord.Inputs
}

func (m *DifyTask) GetOutputs() map[string]interface{} {
	m.Lock()
	defer m.Unlock()
	return m.outputs
}

func (m *DifyTask) SetOutputs(outputs map[string]any) {
	m.Lock()
	defer m.Unlock()
	m.outputs = outputs
}

func (m *DifyTask) GetOutputValue() interface{} {
	m.Lock()
	defer m.Unlock()
	if m.outputs == nil || len(m.outputs) == 0 {
		return nil
	}
	for k, v := range m.outputs {
		if k == "app_id" || k == "workflow_run_id" {
			continue
		}
		return v
	}
	return nil
}
