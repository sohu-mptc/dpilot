package conditionnode

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"reflect"
	"strconv"
	"strings"

	constant2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels/nodes"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/utils"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
	"k8s.io/klog/v2"
)

// IfElseRunnerInterface exposes Compare so callers (and tests) can use an abstraction.
type IfElseRunnerInterface interface {
	Compare() (string, error)
}

// NewIfElseRunnerFn is a factory variable that returns an IfElseRunnerInterface. It
// defaults to NewIfElseRunner but tests can override it.
var NewIfElseRunnerFn = func(ctx *context.WorkflowContext, ifElseNodeParams *nodes.GraphIfElseNodeData) IfElseRunnerInterface {
	return NewIfElseRunner(ctx, ifElseNodeParams)
}

type IfElseRunner struct {
	ctx              *context.WorkflowContext
	ifElseNodeParams *nodes.GraphIfElseNodeData
}

func NewIfElseRunner(ctx *context.WorkflowContext, ifElseNodeParams *nodes.GraphIfElseNodeData) *IfElseRunner {
	return &IfElseRunner{
		ctx:              ctx,
		ifElseNodeParams: ifElseNodeParams,
	}
}

func (m *IfElseRunner) Compare() (string, error) {
	for _, c := range m.ifElseNodeParams.Case {
		caseComparatorResult, err := CaseComparator(c, m.ctx, nil)
		if err != nil {
			return "", err
		}
		if caseComparatorResult {
			return c.CaseId, nil
		}
	}
	return "", nil
}

func CaseComparator(data *nodes.IfElseCaseData, ctx *context.WorkflowContext, files map[string]any) (bool, error) {
	for _, condition := range data.Condition {
		conditionResult, err := false, error(nil)
		if files == nil {
			conditionResult, err = conditionComparator(condition, ctx)
		} else {
			conditionResult, err = subConditionComparator(files, condition, ctx)
		}
		if err != nil {
			return false, err
		}
		if data.LogicalOperator == constant2.And.String() {
			if !conditionResult {
				return false, nil
			}
		}
		if data.LogicalOperator == constant2.Or.String() {
			if conditionResult {
				return true, nil
			}
		}
	}
	if data.LogicalOperator == constant2.And.String() {
		return true, nil
	} else {
		return false, nil
	}
}

func conditionComparator(data *nodes.IfElseConditionData, ctx *context.WorkflowContext) (bool, error) {
	switch data.VarType {
	case "number":
		return NumberComparator(data, ctx)
	case "string":
		return StringComparator(data, ctx)
	case "file":
		return FileComparator(data, ctx)
	case "array[file]":
		return FilesComparator(data, ctx)
	default:
		klog.Error("invalid var_type", "varType", data.VarType)
		return false, errors.New("invalid var_type")
	}
}

func NumberComparator(condition *nodes.IfElseConditionData, ctx *context.WorkflowContext) (bool, error) {
	leftValue, err := queryLeftValue(condition, ctx)
	if err != nil {
		klog.ErrorS(err, " valueLocation", condition.VariableSelector)
		return false, err
	}
	rightValue := condition.Value

	return doNumberCompare(leftValue, rightValue, condition.ComparisonOperator, ctx)
}

func StringComparator(condition *nodes.IfElseConditionData, ctx *context.WorkflowContext) (bool, error) {
	leftValue, err := queryLeftValue(condition, ctx)
	if err != nil {
		klog.ErrorS(err, " valueLocation", condition.VariableSelector)
		return false, err
	}
	rightValue := condition.Value
	return doStringCompare(leftValue, rightValue, condition.ComparisonOperator, ctx)
}

func FileComparator(condition *nodes.IfElseConditionData, ctx *context.WorkflowContext) (bool, error) {
	leftValue, err := queryLeftValue(condition, ctx)
	if err != nil {
		klog.ErrorS(err, " valueLocation", condition.VariableSelector)
		return false, err
	}
	var file map[string]any
	if err := json.Unmarshal([]byte(leftValue), &file); err != nil {
		return condition.ComparisonOperator == constant2.NotExists.String(), nil
	}
	url := file["url"]
	if condition.ComparisonOperator == constant2.Exists.String() {
		return url != nil && url != "", nil
	}
	if condition.ComparisonOperator == constant2.NotExists.String() {
		return url == nil || url == "", nil
	}
	return false, nil
}

func FilesComparator(condition *nodes.IfElseConditionData, ctx *context.WorkflowContext) (bool, error) {
	leftValue, err := queryLeftValue(condition, ctx)
	if err != nil {
		klog.ErrorS(err, " valueLocation", condition.VariableSelector)
		return false, err
	}

	var files []map[string]any
	err = json.Unmarshal([]byte(leftValue), &files)

	if condition.ComparisonOperator == constant2.NotExists.String() {
		return err != nil || len(files) == 0, nil
	}
	if condition.ComparisonOperator == constant2.Exists.String() {
		return len(files) > 0, nil
	}

	for _, file := range files {
		subCase := condition.SubVariableCondition
		caseComparatorResult, err := CaseComparator(subCase, ctx, file)
		if err != nil {
			return false, err
		}
		switch condition.ComparisonOperator {
		case constant2.AllOf.String():
			if !caseComparatorResult {
				return false, nil
			}
		case constant2.Contains.String():
			if caseComparatorResult {
				return true, nil
			}
		case constant2.NotContains.String():
			if caseComparatorResult {
				return false, nil
			}
		}
	}
	if condition.ComparisonOperator == constant2.AllOf.String() || condition.ComparisonOperator == constant2.NotExists.String() {
		return true, nil
	} else {
		return false, nil
	}
}

func subConditionComparator(file map[string]any, condition *nodes.IfElseConditionData, ctx *context.WorkflowContext) (bool, error) {
	switch condition.Key {
	case constant2.Type.String(), constant2.TransferMethod.String():
		leftValue := file[condition.Key]
		if leftValue == nil {
			return false, nil
		}
		return doGroupCompare(leftValue.(string), condition.Value, condition.ComparisonOperator)
	case constant2.Name.String():
		leftValue := file["filename"]
		rightValue := condition.Value
		return doStringCompare(leftValue.(string), rightValue, condition.ComparisonOperator, ctx)
	case constant2.Size.String(), constant2.Url.String(), constant2.Extension.String(), constant2.MimeType.String():
		leftValue := file[condition.Key]
		if leftValue == nil {
			return false, nil
		}
		rightValue := condition.Value
		return doNumberCompare(leftValue.(string), rightValue, condition.ComparisonOperator, ctx)
	default:
		klog.Error("invalid key", "key", condition.Key)
		return false, errors.New("invalid key")
	}
}

func queryLeftValue(condition *nodes.IfElseConditionData, ctx *context.WorkflowContext) (string, error) {
	value, err := ctx.GetNodeOutputValue(condition.VariableSelector)
	if err != nil {
		return "", err
	}
	if reflect.TypeOf(value).String() == "string" {
		return value.(string), nil
	}
	return fmt.Sprintf("%v", value), nil
}

func queryValue(key string, ctx *context.WorkflowContext) (string, error) {
	if strings.HasPrefix(key, "{{") && strings.HasSuffix(key, "}}") {
		value, err := utils.AssignValue(ctx, key)
		if err != nil {
			klog.ErrorS(err, " key： ", key, " map: ", &ctx.NodeExecMaps)
			return "", err
		}
		key = value
	}
	return key, nil
}

func doNumberCompare(leftValue string, rightValue string, comparisonOperator string, ctx *context.WorkflowContext) (bool, error) {
	if comparisonOperator == constant2.Exists.String() {
		return leftValue != "", nil
	}
	if comparisonOperator == constant2.NotExists.String() {
		return leftValue == "", nil
	}

	leftNumber, err := strconv.ParseFloat(leftValue, 64)
	if err != nil {
		klog.Error("convert to int failed", "leftValue", leftValue)
		return false, err
	}

	rightValue, err = queryValue(rightValue, ctx)
	if err != nil {
		return false, err
	}

	rightNumber, err := strconv.ParseFloat(rightValue, 64)
	if err != nil {
		klog.Error("convert to int failed", "rightValue", rightValue)
		return false, err
	}
	bigLeftNumber := new(big.Float).SetFloat64(leftNumber)
	bigRightNumber := new(big.Float).SetFloat64(rightNumber)

	gap := bigLeftNumber.Cmp(bigRightNumber)
	switch comparisonOperator {
	case constant2.Equal.String():
		return gap == 0, nil
	case constant2.NotEqual.String():
		return gap != 0, nil
	case constant2.Greater.String():
		return gap > 0, nil
	case constant2.Less.String():
		return gap < 0, nil
	case constant2.GreaterEqual.String():
		return gap >= 0, nil
	case constant2.LessEqual.String():
		return gap <= 0, nil
	default:
		klog.Error("invalid comparison operator", "comparisonOperator", comparisonOperator)
		return false, errors.New("invalid comparison operator")
	}
}

func doStringCompare(leftValue string, rightValue string, comparisonOperator string, ctx *context.WorkflowContext) (bool, error) {
	rightValue, err := queryValue(rightValue, ctx)
	if err != nil {
		return false, err
	}

	switch comparisonOperator {
	case constant2.Contains.String():
		return strings.Contains(leftValue, rightValue), nil
	case constant2.NotContains.String():
		return !strings.Contains(leftValue, rightValue), nil
	case constant2.StartWith.String():
		return strings.HasPrefix(leftValue, rightValue), nil
	case constant2.EndWith.String():
		return strings.HasSuffix(leftValue, rightValue), nil
	case constant2.Is.String():
		return leftValue == rightValue, nil
	case constant2.IsNot.String():
		return leftValue != rightValue, nil
	case constant2.Empty.String():
		return leftValue == "", nil
	case constant2.NotEmpty.String():
		return leftValue != "", nil
	default:
		klog.Error("invalid comparison operator", "comparisonOperator", comparisonOperator)
		return false, errors.New("invalid comparison operator")
	}
}

func doGroupCompare(leftValue string, rightValue string, comparisonOperator string) (bool, error) {
	var rightValues []string
	err := json.Unmarshal([]byte(rightValue), &rightValues)
	if err != nil {
		klog.Error("doSubCompare unmarshal failed", "value", rightValues)
		return false, err
	}

	if comparisonOperator == constant2.In.String() {
		return contains(rightValues, leftValue), nil
	}
	if comparisonOperator == constant2.NotIn.String() {
		return !contains(rightValues, leftValue), nil
	}
	return false, nil
}

func contains(values []string, value string) bool {
	for _, v := range values {
		if v == value {
			return true
		}
	}
	return false
}
