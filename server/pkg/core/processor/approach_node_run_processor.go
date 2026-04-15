package processor

import (
	"time"

	"github.com/sohu-mptc/dpilot/server/cmd/dpilot/app/configuration"
	constant2 "github.com/sohu-mptc/dpilot/server/pkg/core/constant"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/base"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/nodeengine"
	"github.com/sohu-mptc/dpilot/server/pkg/core/repo/dpilot"
	"k8s.io/klog/v2"
)

type ApproachNodeRunProcessor struct {
	startNodeRunEngine        *nodeengine.NodeRunEngine
	endNodeRunEngine          *nodeengine.NodeRunEngine
	codeNodeRunEngine         *nodeengine.NodeRunEngine
	llmNodeRunEngine          *nodeengine.NodeRunEngine
	httpRequestEngine         *nodeengine.NodeRunEngine
	ifElseEngine              *nodeengine.NodeRunEngine
	variableAggregatorEngine  *nodeengine.NodeRunEngine
	iterationEngine           *nodeengine.NodeRunEngine
	iterationStartEngine      *nodeengine.NodeRunEngine
	toolNodeRunEngine         *nodeengine.NodeRunEngine
	listOperatorNodeRunEngine *nodeengine.NodeRunEngine
	taskGroupMgr              *dpilot.DPilotTaskGroupManager
	flags                     *configuration.Config

	// collect pending data count
	lastCollectNodeRunEngineCountCountMs int64
	collectNodeRunEngineCountIntervalMs  int64
}

func NewApproachNodeRunProcessor(taskGroupMgr *dpilot.DPilotTaskGroupManager, flags *configuration.Config) *ApproachNodeRunProcessor {
	startNodeRunEngine := nodeengine.NewNodeRunEngine(constant2.DifyNodeTypeStart, flags.StartNodeEngineMaxConcurrentCount)
	endNodeRunEngine := nodeengine.NewNodeRunEngine(constant2.DifyNodeTypeEnd, flags.EndNodeEngineMaxConcurrentCount)
	codeNodeRunEngine := nodeengine.NewNodeRunEngine(constant2.DifyNodeTypeCode, flags.CodeNodeEngineMaxConcurrentCount)
	llmNodeRunEngine := nodeengine.NewNodeRunEngine(constant2.DifyNodeTypeLLm, flags.LlmNodeEngineMaxConcurrentCount)
	httpRequestEngine := nodeengine.NewNodeRunEngine(constant2.DifyNodeTypeHttpRequest, flags.HttpRequestNodeEngineMaxConcurrentCount)
	ifElseEngine := nodeengine.NewNodeRunEngine(constant2.DifyNodeTypeIfElse, flags.IfElseNodeEngineMaxConcurrentCount)
	variableAggregatorEngine := nodeengine.NewNodeRunEngine(constant2.DifyNodeTypeVariableAggregator, flags.VariableAggregatorNodeEngineMaxConcurrentCount)
	iterationEngine := nodeengine.NewNodeRunEngine(constant2.DifyNodeTypeIteration, flags.IterationNodeEngineMaxConcurrentCount)
	iterationStartEngine := nodeengine.NewNodeRunEngine(constant2.DifyNodeTypeIterationStart, flags.IterationStartNodeEngineMaxConcurrentCount)
	toolNodeRunEngine := nodeengine.NewNodeRunEngine(constant2.DifyNodeTypeTool, flags.ToolNodeEngineMaxConcurrentCount)
	listOperatorNodeRunEngine := nodeengine.NewNodeRunEngine(constant2.DifyNodeTypeListOperator, flags.ListOperatorNodeEngineMaxConcurrentCount)

	startNodeRunEngine.Start()
	endNodeRunEngine.Start()
	codeNodeRunEngine.Start()
	llmNodeRunEngine.Start()
	httpRequestEngine.Start()
	ifElseEngine.Start()
	variableAggregatorEngine.Start()
	iterationEngine.Start()
	iterationStartEngine.Start()
	toolNodeRunEngine.Start()
	listOperatorNodeRunEngine.Start()

	return &ApproachNodeRunProcessor{
		startNodeRunEngine:        startNodeRunEngine,
		endNodeRunEngine:          endNodeRunEngine,
		codeNodeRunEngine:         codeNodeRunEngine,
		llmNodeRunEngine:          llmNodeRunEngine,
		httpRequestEngine:         httpRequestEngine,
		ifElseEngine:              ifElseEngine,
		variableAggregatorEngine:  variableAggregatorEngine,
		iterationEngine:           iterationEngine,
		iterationStartEngine:      iterationStartEngine,
		toolNodeRunEngine:         toolNodeRunEngine,
		listOperatorNodeRunEngine: listOperatorNodeRunEngine,
		taskGroupMgr:              taskGroupMgr,
		flags:                     flags,

		lastCollectNodeRunEngineCountCountMs: 0,
		collectNodeRunEngineCountIntervalMs:  flags.CollectMetricsProcessorIntervalInMs,
	}
}

func (m *ApproachNodeRunProcessor) Process() {
	m.processTaskNode(constant.Start, m.startNodeRunEngine)
	m.processTaskNode(constant.End, m.endNodeRunEngine)
	m.processTaskNode(constant.Code, m.codeNodeRunEngine)
	m.processTaskNode(constant.Llm, m.llmNodeRunEngine)
	m.processTaskNode(constant.HttpRequest, m.httpRequestEngine)
	m.processTaskNode(constant.IfElse, m.ifElseEngine)
	m.processTaskNode(constant.VariableAggregator, m.variableAggregatorEngine)
	m.processTaskNode(constant.Iteration, m.iterationEngine)
	m.processTaskNode(constant.IterationStart, m.iterationStartEngine)
	m.processTaskNode(constant.Tool, m.toolNodeRunEngine)
	m.processTaskNode(constant.ListOperator, m.listOperatorNodeRunEngine)
	nowMs := time.Now().UnixMilli()
	if nowMs-m.lastCollectNodeRunEngineCountCountMs > m.collectNodeRunEngineCountIntervalMs {
		m.lastCollectNodeRunEngineCountCountMs = nowMs
	}
}

func (m *ApproachNodeRunProcessor) processTaskNode(nodeType constant.NodeType, engine *nodeengine.NodeRunEngine) {
	curNodeRunningCount := engine.GetTaskCount()
	maxWorkflowCount := m.getMaxConcurrentCount(nodeType)
	if curNodeRunningCount >= maxWorkflowCount {
		klog.InfoS("ApproachNodeRunProcessor:NodeRunEngineLimitReached",
			"NodeType", nodeType.String(),
			"CurWorkflowCount",
			curNodeRunningCount,
			"MaxWorkflowConcurrentCount",
			maxWorkflowCount)
		return
	}

	jobIds := m.taskGroupMgr.GetAllGroupIds()

	for _, jobId := range jobIds {
		taskGroup, exists := m.taskGroupMgr.GetDPilotTaskGroup(jobId)
		if !exists {
			continue
		}
		for i := 0; i < taskGroup.GetPriority(); i++ {
			if taskId, baseNode := taskGroup.SelectNodeToStart(nodeType); taskId != -1 {
				engine.AddOneTask(jobId, taskId, baseNode, m)
			}
		}
	}
}

func (m *ApproachNodeRunProcessor) WorkflowPostRun(jobId string, taskId int64, node base.BaseNode) {
	klog.InfoS("ApproachNodeRunProcessor:WorkflowPostRun",
		"JobId", jobId,
		"TaskId", taskId,
		"NodeId", node.GetId(),
		"NodeType", node.GetNodeType().String(),
		"Title", node.GetTitle())
	taskGroup, exists := m.taskGroupMgr.GetDPilotTaskGroup(jobId)
	if !exists {
		klog.Warningf("WorkflowPostRun:TaskGroupNotFound JobId:%s", jobId)
		return
	}
	taskGroup.InformNodeStop(taskId, node)
}

func (m *ApproachNodeRunProcessor) getMaxConcurrentCount(nodeType constant.NodeType) int {
	switch nodeType {
	case constant.Start:
		return m.flags.StartNodeEngineMaxConcurrentCount
	case constant.End:
		return m.flags.EndNodeEngineMaxConcurrentCount
	case constant.Code:
		return m.flags.CodeNodeEngineMaxConcurrentCount
	case constant.Llm:
		return m.flags.LlmNodeEngineMaxConcurrentCount
	case constant.HttpRequest:
		return m.flags.HttpRequestNodeEngineMaxConcurrentCount
	case constant.IfElse:
		return m.flags.IfElseNodeEngineMaxConcurrentCount
	case constant.VariableAggregator:
		return m.flags.VariableAggregatorNodeEngineMaxConcurrentCount
	case constant.Iteration:
		return m.flags.IterationNodeEngineMaxConcurrentCount
	case constant.IterationStart:
		return m.flags.IterationStartNodeEngineMaxConcurrentCount
	case constant.Tool:
		return m.flags.ToolNodeEngineMaxConcurrentCount
	case constant.ListOperator:
		return m.flags.ListOperatorNodeEngineMaxConcurrentCount
	default:
		return 1
	}
}
