package nodes

import (
	"sort"
	"strconv"
	"strings"

	constant2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels/nodes"
	context2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
	"k8s.io/klog/v2"
)

type ListOperatorNode struct {
	BaseNodeImpl
}

func NewListOperatorNode(ctx *context2.WorkflowContext, graphNode *difymodels.GraphNode) *ListOperatorNode {
	node := &ListOperatorNode{
		BaseNodeImpl{
			nodeType:  constant2.ListOperator,
			ctx:       ctx,
			graphNode: graphNode,
		},
	}
	node.NodeRunner = node
	return node
}

func (m *ListOperatorNode) RunNode(nodeExec *context2.NodeExecution) error {
	nodeExec.Outputs = make(map[string]any)
	listOperator := m.graphNode.Data.ListOperatorData
	input, err := m.ctx.GetNodeOutputValue(listOperator.Variable)
	if err != nil {
		klog.ErrorS(err, "get node output value failed", "run_id", m.ctx.RunId, "task_id", m.ctx.TaskId, "input", input)
		return err
	}

	list := m.doCompare(input, listOperator)
	if list == nil || len(list) == 0 {
		klog.InfoS("list is empty", "run_id", m.ctx.RunId, "task_id", m.ctx.TaskId, "input", input)
		nodeExec.Outputs["result"] = []struct{}{}
		nodeExec.Outputs["first_record"] = nil
		nodeExec.Outputs["last_record"] = nil
		return nil
	}
	if listOperator.ExtractBy.Enabled {
		index, err := strconv.Atoi(listOperator.ExtractBy.Series)
		if err != nil {
			klog.ErrorS(err, "extractBy series is not a number", "series", listOperator.ExtractBy.Series)
			return err
		}
		var single any
		if index > len(list) {
			single = ""
		} else {
			single = list[index-1]
		}
		list = []any{single}
	}
	if listOperator.Limit.Enabled {
		if listOperator.Limit.Size < len(list) {
			nodeExec.Outputs["result"] = list[:listOperator.Limit.Size]
		}
	}
	nodeExec.Outputs["result"] = list
	nodeExec.Outputs["first_record"] = list[0]
	nodeExec.Outputs["last_record"] = list[len(list)-1]
	return nil
}

func (m *ListOperatorNode) compareNumber(value int, condition nodes.GraphListOperatorNodeFilterCondition) bool {
	intValue, err := strconv.Atoi(condition.Value)
	if err != nil {
		return false
	}
	switch condition.ComparisonOperator {
	case constant2.Equal.String():
		return value == intValue
	case constant2.NotEqual.String():
		return value != intValue
	case constant2.Greater.String():
		return value > intValue
	case constant2.GreaterEqual.String():
		return value >= intValue
	case constant2.Less.String():
		return value < intValue
	case constant2.LessEqual.String():
		return value <= intValue
	}
	return false
}

func (m *ListOperatorNode) compareString(value string, condition nodes.GraphListOperatorNodeFilterCondition) bool {
	switch condition.ComparisonOperator {
	case constant2.Equal.String():
		return value == condition.Value
	case constant2.NotEqual.String():
		return value != condition.Value
	case constant2.Contains.String():
		return value == condition.Value
	case constant2.NotContains.String():
		return value != condition.Value
	case constant2.StartWith.String():
		return strings.HasPrefix(value, condition.Value)
	case constant2.EndWith.String():
		return strings.HasSuffix(value, condition.Value)
	case constant2.Empty.String():
		return value == ""
	case constant2.NotEmpty.String():
		return value != ""
	}
	return false
}

func (m *ListOperatorNode) doCompare(input any, listOperator *nodes.GraphListOperatorNodeData) []any {
	if input == nil {
		return nil
	}
	result := make([]any, 0)
	inputList := input.([]any)
	switch listOperator.ItemVarType {
	case "number":
		list := make([]int, 0)
		for _, value := range inputList {
			list = append(list, int(value.(float64)))
		}

		if listOperator.FilterBy.Enabled {
			for _, condition := range listOperator.FilterBy.Conditions {
				valueHolder := make([]int, 0)
				for _, value := range list {
					if m.compareNumber(value, condition) {
						valueHolder = append(valueHolder, value)
					}
				}
				list = valueHolder
			}
		}
		if listOperator.OrderBy.Enabled {
			switch listOperator.OrderBy.Value {
			case "asc":
				sort.Sort(sort.IntSlice(list))
			case "desc":
				sort.Sort(sort.Reverse(sort.IntSlice(list)))
			}
		}
		for _, value := range list {
			result = append(result, value)
		}
		return result
	case "string":
		list := make([]string, 0)
		for _, value := range inputList {
			list = append(list, value.(string))
		}
		if listOperator.FilterBy.Enabled {
			for _, condition := range listOperator.FilterBy.Conditions {
				valueHolder := make([]string, 0)
				for _, value := range list {
					if m.compareString(value, condition) {
						valueHolder = append(valueHolder, value)
					}
				}
				list = valueHolder
			}
		}
		if listOperator.OrderBy.Enabled {
			switch listOperator.OrderBy.Value {
			case "asc":
				sort.Strings(list)
			case "desc":
				sort.Sort(sort.Reverse(sort.StringSlice(list)))
			}
		}
		for _, value := range list {
			result = append(result, value)
		}
		return result
	default:
		klog.ErrorS(nil, "env variables not found valueType ", listOperator.VarType)
		return nil
	}
}
