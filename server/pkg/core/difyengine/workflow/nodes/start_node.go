package nodes

import (
	"fmt"
	"reflect"

	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
	difymodels2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	context2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
	"k8s.io/klog/v2"
)

type StartNode struct {
	BaseNodeImpl
}

func NewStartNode(ctx *context2.WorkflowContext, graphNode *difymodels2.GraphNode) *StartNode {
	startNode := &StartNode{
		BaseNodeImpl{
			nodeType:  constant.Start,
			ctx:       ctx,
			graphNode: graphNode,
		},
	}
	startNode.NodeRunner = startNode
	return startNode
}

func (m *StartNode) GetId() string {
	return m.graphNode.Id
}

func (m *StartNode) RunNode(nodeExec *context2.NodeExecution) error {
	inputs, err := m.getInputs()
	if err != nil {
		nodeExec.SetFailed(err.(*difymodels2.NodeRunError))
		return err
	}
	nodeExec.Inputs = inputs

	outputs := make(map[string]any)
	for k, v := range nodeExec.Inputs {
		outputs[k] = v
	}

	nodeExec.Outputs = outputs
	return nil
}

func normalizeCheckboxValue(val any) (bool, bool) {
	switch v := val.(type) {
	case bool:
		return v, true
	case int:
		if v == 0 || v == 1 {
			return v == 1, true
		}
	case int32:
		if v == 0 || v == 1 {
			return v == 1, true
		}
	case int64:
		if v == 0 || v == 1 {
			return v == 1, true
		}
	case float64:
		if v == 0 || v == 1 {
			return v == 1, true
		}
	}
	return false, false
}

func (m *StartNode) getInputs() (map[string]any, error) {
	inputs := make(map[string]any)
	for _, variable := range m.graphNode.Data.StartData.Variables {
		val, exists := m.ctx.UserInputs[variable.Variable]
		if !exists {
			if variable.Required {
				err := difymodels2.NewNodeRunError(
					fmt.Sprintf("variable \\\"%s\\\" missing in user inputs", variable.Variable),
					-1,
					false)
				return nil, err
			}
			if variable.Type == "number" {
				inputs[variable.Variable] = int64(0)
			} else if variable.Type == "checkbox" || variable.Type == "check_box" {
				inputs[variable.Variable] = false
			} else {
				inputs[variable.Variable] = ""
			}
		} else {
			switch variable.Type {
			case "number":
				realType := reflect.TypeOf(val).String()
				if realType != "float64" && realType != "int64" && realType != "int" && realType != "int32" {
					err := difymodels2.NewNodeRunError(
						fmt.Sprintf("variable \\\"%s\\\" parameter type not match", variable.Variable),
						-1,
						false)
					klog.ErrorS(err, "StartNodeParamTypeNotMatch",
						"AppId", m.ctx.Workflow.AppId,
						"RunId", m.ctx.RunId,
						"VariableType", variable.Type,
						"RealType", reflect.TypeOf(val).String())
					return nil, err
				}
			case "text-input", "paragraph", "select", "file", "file-list":
				if reflect.TypeOf(val).String() != "string" {
					err := difymodels2.NewNodeRunError(
						fmt.Sprintf("variable \\\"%s\\\" parameter type not match", variable.Variable),
						-1,
						false)
					klog.ErrorS(err, "StartNodeParamTypeNotMatch",
						"AppId", m.ctx.Workflow.AppId,
						"RunId", m.ctx.RunId,
						"VariableType", variable.Type,
						"RealType", reflect.TypeOf(val).String())
					return nil, err
				}
			case "checkbox", "check_box":
				boolVal, ok := normalizeCheckboxValue(val)
				if !ok {
					err := difymodels2.NewNodeRunError(
						fmt.Sprintf("variable \\\"%s\\\" parameter type not match", variable.Variable),
						-1,
						false)
					klog.ErrorS(err, "StartNodeParamTypeNotMatch",
						"AppId", m.ctx.Workflow.AppId,
						"RunId", m.ctx.RunId,
						"VariableType", variable.Type,
						"RealType", reflect.TypeOf(val).String())
					return nil, err
				}
				val = boolVal
			default:
				{
					err := difymodels2.NewNodeRunError(
						fmt.Sprintf("variable %s type %s not supported", variable.Variable, variable.Type),
						-1,
						false)
					klog.ErrorS(err, "StartNodeParamTypeNotSupport",
						"AppId", m.ctx.Workflow.AppId,
						"RunId", m.ctx.RunId,
						"NodeId", m.GetId(),
						"VariableName", variable.Variable,
						"VariableType", variable.Type)
					return nil, err
				}
			}
			inputs[variable.Variable] = val
		}
	}
	return inputs, nil
}
