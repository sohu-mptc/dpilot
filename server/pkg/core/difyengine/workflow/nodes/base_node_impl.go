package nodes

import (
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
	difymodels2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	context2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
	"k8s.io/klog/v2"
)

type NodeRunner interface {
	RunNode(nodeExec *context2.NodeExecution) error
}

type BaseNodeImpl struct {
	nodeType  constant.NodeType
	ctx       *context2.WorkflowContext
	graphNode *difymodels2.GraphNode
	NodeRunner
}

func (m *BaseNodeImpl) GetId() string {
	return m.graphNode.Id
}

func (m *BaseNodeImpl) GetNodeType() constant.NodeType {
	return m.nodeType
}

func (m *BaseNodeImpl) GetTitle() string {
	return m.graphNode.Data.Title
}

func (m *BaseNodeImpl) Run() error {
	nodeExec := context2.NewNodeExecution(m.ctx.Workflow.AppId, m.graphNode.Id, m.graphNode.Data.Title, m.ctx.RunId, m.nodeType)
	defer func() {
		if r := recover(); r != nil {
			klog.ErrorS(r.(error), "NodeRunEngine:RunNode runtime error",
				"app_id", m.ctx.Workflow.AppId,
				"run_id", m.ctx.RunId,
				"taskId", m.ctx.TaskId,
				"node_id", m.graphNode.Id,
				"node_type", m.nodeType.String())
			err := difymodels2.NewNodeRunError(r.(error).Error(), -1, false)
			nodeExec.SetFailed(err.(*difymodels2.NodeRunError))
			m.ctx.NodeExecMaps[m.graphNode.Id] = nodeExec
			return
		}
	}()
	if err := m.RunNode(nodeExec); err != nil {
		m.ctx.NodeExecMaps[m.graphNode.Id] = nodeExec
		klog.ErrorS(err, "NodeRunEngine:RunNode error",
			"app_id", m.ctx.Workflow.AppId,
			"run_id", m.ctx.RunId,
			"taskId", m.ctx.TaskId,
			"node_id", m.graphNode.Id,
			"node_type", m.nodeType.String())
		return err
	}
	nodeExec.SetSucceeded()
	klog.InfoS("NodeRunEngine:RunNode",
		"app_id", m.ctx.Workflow.AppId,
		"run_id", m.ctx.RunId,
		"taskId", m.ctx.TaskId,
		"node_id", m.graphNode.Id,
		"node_type", m.nodeType.String())
	m.ctx.NodeExecMaps[m.graphNode.Id] = nodeExec
	return nil
}
