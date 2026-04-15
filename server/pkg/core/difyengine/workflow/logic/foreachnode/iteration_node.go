package foreachnode

import (
	"maps"

	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels/nodes"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/base"
	context2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
	"k8s.io/klog/v2"
)

// IterationRunnerInterface allows tests to inject a fake runner.
type IterationRunnerInterface interface {
	DoIteration() ([]any, error)
}

// NewIterationRunnerFn is a factory variable defaulting to NewIterationRunner.
var NewIterationRunnerFn = func(nodeConfig *nodes.GraphIterationNodeData, ctx *context2.WorkflowContext, graphNode *difymodels.GraphNode) IterationRunnerInterface {
	return NewIterationRunner(nodeConfig, ctx, graphNode)
}

type IterationRunner struct {
	nodeConfig *nodes.GraphIterationNodeData
	ctx        *context2.WorkflowContext
	graphNode  *difymodels.GraphNode
}

func NewIterationRunner(nodeConfig *nodes.GraphIterationNodeData, ctx *context2.WorkflowContext, graphNode *difymodels.GraphNode) *IterationRunner {
	return &IterationRunner{
		nodeConfig: nodeConfig,
		ctx:        ctx,
		graphNode:  graphNode,
	}
}

func (m *IterationRunner) DoIteration() ([]any, error) {
	iteratorSelector := m.nodeConfig.IteratorSelector
	value, err := m.ctx.GetNodeOutputValue(iteratorSelector)
	if err != nil {
		klog.ErrorS(err, "get node output value failed", "nodeId", m.nodeConfig.Id)
		return nil, err
	}
	params := value.([]any)
	return m.runner(params)
}

func (m *IterationRunner) doSingleTask(param any, index int) (any, error) {
	execMap := m.ctx.NodeExecMaps
	execMap[m.graphNode.Id] = &context2.NodeExecution{
		Outputs: map[string]any{"item": param, "index": index},
	}
	err := m.subNodeRunner()
	if err != nil {
		klog.ErrorS(err, "sub node runner failed", "nodeId", m.graphNode.Id)
		return nil, err
	}
	outputSelector := m.nodeConfig.OutputSelector
	outputValue, err := m.ctx.GetNodeOutputValue(outputSelector)
	if err != nil {
		klog.ErrorS(err, "get node output value failed", "nodeId", m.nodeConfig.Id)
		return nil, err
	}
	return outputValue, nil
}

func (m *IterationRunner) subNodeRunner() error {
	sourceNodeId := m.nodeConfig.StartNodeId
	edges := m.ctx.Workflow.Graph.Edges
	var queue []base.BaseNode
	queue = append(queue, m.ctx.GetNextNode(sourceNodeId))
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		err := node.Run()
		if err != nil {
			return err
		}
		for _, edge := range edges {
			if edge.Source == node.GetId() {
				nextNode := m.ctx.GetNextNode(edge.Target)
				if nextNode != nil {
					queue = append(queue, nextNode)
					break
				}
			}
		}
	}
	return nil
}

func (m *IterationRunner) runner(params []any) ([]any, error) {
	res := make([]any, 0)
	index := 0
	for _, param := range params {
		oldNodeDegreeMap := make(map[string]int)
		oldCompletedNodeMap := make(map[string]any)
		maps.Copy(oldNodeDegreeMap, m.ctx.NodeDegreeMap)
		maps.Copy(oldCompletedNodeMap, m.ctx.CompletedNodeMap)
		subRes, err := m.doSingleTask(param, index)
		if err != nil {
			switch m.nodeConfig.ErrorHandleMode {
			case "terminated":
				return nil, err
			case "continue-on-error":
				res = append(res, nil)
			case "remove-abnormal-output":
				continue
			default:
				return nil, err
			}
		} else {
			res = append(res, subRes)
		}
		index++
		m.ctx.NodeDegreeMap = oldNodeDegreeMap
		m.ctx.CompletedNodeMap = oldCompletedNodeMap
	}
	return res, nil
}
