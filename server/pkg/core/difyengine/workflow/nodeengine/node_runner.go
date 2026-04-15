package nodeengine

import (
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/base"
	"k8s.io/klog/v2"
)

type WorkflowPostRun interface {
	WorkflowPostRun(jobId string, taskId int64, node base.BaseNode)
}

type NodeRunner struct {
	jobId      string
	taskId     int64
	node       base.BaseNode
	postRunner WorkflowPostRun
}

func NewNodeRunner(jobId string, taskId int64, node base.BaseNode, postRunner WorkflowPostRun) *NodeRunner {
	return &NodeRunner{
		jobId:      jobId,
		taskId:     taskId,
		node:       node,
		postRunner: postRunner,
	}
}

func (m *NodeRunner) Run() {
	if m.node == nil {
		klog.Fatal("NodeRunner:EmptyNode")
		return
	}
	if err := m.node.Run(); err == nil {
		klog.InfoS("NodeRunner",
			"NodeId", m.node.GetId(),
			"NodeType", m.node.GetNodeType().String())
	} else {
		klog.ErrorS(err, "NodeRunner",
			"NodeId", m.node.GetId(),
			"NodeType", m.node.GetNodeType().String())
	}

	if m.postRunner != nil {
		m.postRunner.WorkflowPostRun(m.jobId, m.taskId, m.node)
	}
}
