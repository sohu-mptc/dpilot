package nodes

import (
	"errors"

	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	context2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
	"k8s.io/klog/v2"
)

type VariableAggregatorNode struct {
	BaseNodeImpl
}

func NewVariableAggregatorNode(ctx *context2.WorkflowContext, graphNode *difymodels.GraphNode) *VariableAggregatorNode {
	node := &VariableAggregatorNode{
		BaseNodeImpl{
			nodeType:  constant.VariableAggregator,
			ctx:       ctx,
			graphNode: graphNode,
		},
	}
	node.NodeRunner = node
	return node
}

func (m *VariableAggregatorNode) RunNode(nodeExec *context2.NodeExecution) error {
	data := m.graphNode.Data.VariableAggregatorData
	if data == nil {
		err := errors.New("variable_aggregator_data is nil")
		klog.ErrorS(err, "nodeId", m.graphNode.Id)
		return err
	}
	outputs := nodeExec.Outputs
	if outputs == nil {
		outputs = make(map[string]any)
	}
	if data.AdvancedSettings != nil && data.AdvancedSettings.GroupEnabled == true {
		groups := data.AdvancedSettings.Groups
		if groups == nil || len(groups) == 0 {
			err := errors.New("groups is nil or empty")
			klog.ErrorS(err, "nodeId", m.graphNode.Id)
			return err
		}
		for _, group := range groups {
			variable, err := m.putSingleVariable(group.Variables)
			if err != nil {
				err := errors.New("putSingleVariable failed")
				klog.ErrorS(err, "nodeId", m.graphNode.Id)
				return err
			}
			outputs[group.GroupName] = variable
		}
	} else {
		value, err := m.putSingleVariable(m.graphNode.Data.VariableAggregatorData.Variables)
		if err != nil {
			err := errors.New("putSingleVariable failed")
			klog.ErrorS(err, "nodeId", m.graphNode.Id)
			return err
		}
		outputs = value
	}
	nodeExec.Outputs = outputs
	return nil
}

func (m *VariableAggregatorNode) putSingleVariable(variables [][]string) (map[string]any, error) {
	if variables == nil {
		err := errors.New("variables is nil")
		klog.ErrorS(err, "nodeId", m.graphNode.Id)
		return nil, err
	}
	groupResult := make(map[string]any)
	for _, variable := range variables {
		value := m.queryValue(variable)
		if value == "" {
			continue
		}
		groupResult["output"] = value
	}
	return groupResult, nil
}

func (m *VariableAggregatorNode) queryValue(params []string) any {
	value, err := m.ctx.GetNodeOutputValue(params)
	if err != nil {
		return ""
	}
	return value
}
