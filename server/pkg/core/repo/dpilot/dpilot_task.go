package dpilot

import (
	"sync"

	"github.com/sohu-mptc/dpilot/server/cmd/dpilot/app/configuration"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
	difymodels2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/base"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/nodes"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/data/datamodel"
)

type DPilotTaskStage int

const (
	DPilotTaskStageWait DPilotTaskStage = iota
	DPilotTaskStageRun
	DPilotTaskStageReady
	DPilotTaskStageOutput
	DPilotTaskStageDone
	DPilotTaskStageFailed
)

func (m DPilotTaskStage) String() string {
	switch m {
	case DPilotTaskStageWait:
		return "Wait"
	case DPilotTaskStageRun:
		return "Run"
	case DPilotTaskStageReady:
		return "Ready"
	case DPilotTaskStageOutput:
		return "Output"
	case DPilotTaskStageDone:
		return "Done"
	case DPilotTaskStageFailed:
		return "Failed"
	default:
		return "Unknown"
	}
}

type DPilotTask struct {
	JobId  string
	AppId  string
	ApiKey string

	TaskId int64
	// Inputs map[string]interface{}
	DataRecord *datamodel.DataRecord

	outputs      map[string]interface{}
	message      string
	stage        DPilotTaskStage
	variable     *configuration.Config
	GraphContext *context.WorkflowContext
	sync.Mutex
}

func NewDPilotTask(
	jobId,
	appId,
	apiKey string,
	taskId int64,
	dataRecord *datamodel.DataRecord,
	variable *configuration.Config,
	workflow *difymodels2.Workflow,
	providerModels []*difymodels2.ProviderModel) *DPilotTask {
	return &DPilotTask{
		JobId:      jobId,
		AppId:      appId,
		ApiKey:     apiKey,
		TaskId:     taskId,
		DataRecord: dataRecord,
		stage:      DPilotTaskStageWait,
		variable:   variable,
		GraphContext: context.NewGraphContext(
			jobId,
			"",
			variable.GetPrivateKeyPath(),
			taskId,
			variable.GetLlmLimiterMap(),
			dataRecord.Inputs,
			workflow,
			providerModels,
			nodes.NewNodeBuilderImpl(),
		),
	}
}

func (m *DPilotTask) GetStage() DPilotTaskStage {
	m.Lock()
	defer m.Unlock()
	return m.stage
}

func (m *DPilotTask) SetStage(stage DPilotTaskStage) {
	m.Lock()
	defer m.Unlock()
	m.stage = stage
}

func (m *DPilotTask) GetNodeType() constant.NodeType {
	m.Lock()
	defer m.Unlock()
	nextNodeToRun := m.GraphContext.GetNextNodeToRun()
	if nextNodeToRun == nil {
		return constant.Unknown
	}
	return nextNodeToRun.GetNodeType()
}

func (m *DPilotTask) GetNextNodeToRun() base.BaseNode {
	m.Lock()
	defer m.Unlock()
	return m.GraphContext.GetNextNodeToRun()
}

func (m *DPilotTask) GetMessage() string {
	m.Lock()
	defer m.Unlock()
	return m.message
}

func (m *DPilotTask) SetMessage(message string) {
	m.Lock()
	defer m.Unlock()
	m.message = message
}
func (m *DPilotTask) GetOutputs() map[string]interface{} {
	m.Lock()
	defer m.Unlock()
	return m.outputs
}

func (m *DPilotTask) GetInputs() map[string]interface{} {
	m.Lock()
	defer m.Unlock()
	return m.DataRecord.Inputs
}

func (m *DPilotTask) SetOutputs(outputs map[string]interface{}) {
	m.Lock()
	defer m.Unlock()
	m.outputs = outputs
}
