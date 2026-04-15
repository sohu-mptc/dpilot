package nodes

import (
	"errors"

	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	context2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/logic/conditionnode"
	"k8s.io/klog/v2"
)

type IfElseNode struct {
	BaseNodeImpl
}

func NewIfElseNode(ctx *context2.WorkflowContext, graphNode *difymodels.GraphNode) *IfElseNode {
	node := &IfElseNode{
		BaseNodeImpl{
			nodeType:  constant.IfElse,
			ctx:       ctx,
			graphNode: graphNode,
		},
	}
	node.NodeRunner = node
	return node
}

func (m *IfElseNode) RunNode(nodeExec *context2.NodeExecution) error {
	ifElseData := m.graphNode.Data.IfElseData
	if ifElseData == nil {
		err := errors.New("if_else_data is nil")
		klog.ErrorS(err, "title", m.graphNode.Data.Title)
		return err
	}

	// use injectable factory so tests can override runner
	IfElseRunner := conditionnode.NewIfElseRunnerFn(m.ctx, ifElseData)
	caseId, err := IfElseRunner.Compare()
	if err != nil {
		klog.ErrorS(err, "title", ifElseData.Title, "error", err)
		return err
	}

	outputs := nodeExec.Outputs
	if outputs == nil {
		outputs = make(map[string]any)
	}
	if caseId == "" {
		outputs["result"] = false
		outputs["selected_case_id"] = "false"
	} else {
		outputs["result"] = true
		outputs["selected_case_id"] = caseId
	}
	nodeExec.Outputs = outputs
	return nil
}
