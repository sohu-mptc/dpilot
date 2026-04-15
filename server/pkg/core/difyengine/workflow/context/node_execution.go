package context

import (
	"time"

	constant2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
)

type NodeExecution struct {
	AppId      string
	NodeId     string
	RunId      string
	NodeType   constant2.NodeType
	NodeName   string
	Inputs     map[string]any
	Outputs    map[string]any
	Status     constant2.NodeExecutionStatus
	Error      *difymodels.NodeRunError
	CreatedAt  time.Time
	FinishedAt time.Time
}

func NewNodeExecution(appId, nodeId, nodeName, RunId string, nodeType constant2.NodeType) *NodeExecution {
	return &NodeExecution{
		AppId:    appId,
		NodeId:   nodeId,
		RunId:    RunId,
		NodeType: nodeType,
		NodeName: nodeName,

		Status:    constant2.NodeExecutionRunning,
		CreatedAt: time.Now(),
	}
}

func (m *NodeExecution) SetSucceeded() {
	m.Status = constant2.NodeExecutionSucceeded
	m.Error = nil
	m.FinishedAt = time.Now()
}

func (m *NodeExecution) SetFailed(error *difymodels.NodeRunError) {
	m.Status = constant2.NodeExecutionFailed
	m.Error = error
	m.FinishedAt = time.Now()
}
