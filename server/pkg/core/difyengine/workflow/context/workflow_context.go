package context

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
	difymodels2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/base"
	"github.com/sohu-mptc/dpilot/server/pkg/utils/encryptutils"
	"github.com/sohu-mptc/dpilot/server/pkg/utils/limiterutils"
	"k8s.io/klog/v2"
)

type WorkflowContext struct {
	UserId            string
	RunId             string
	TaskId            int64
	Workflow          *difymodels2.Workflow
	ProviderModels    []*difymodels2.ProviderModel
	LlmLimiterManager *limiterutils.LlmLimiterManager
	UserInputs        map[string]any
	NodeExecMaps      map[string]*NodeExecution
	NodeMap           map[string]*difymodels2.GraphNode
	NodeDegreeMap     map[string]int
	NodeStructureMap  map[string][]string
	CompletedNodeMap  map[string]any
	AppCodeMap        map[string]map[string]string
	PrivateKeyPath    string
	nodeBuilder       NodeBuilder
	__lastNodeId      string
}

// NewGraphContext creates a new WorkflowContext with the provided parameters.
func NewGraphContext(
	userId,
	runId,
	privateKeyPath string,
	taskId int64,
	llmLimitMap map[string]float64,
	userInputs map[string]any,
	workflow *difymodels2.Workflow,
	providerModels []*difymodels2.ProviderModel,
	nodeBuilder NodeBuilder) *WorkflowContext {
	id := runId
	if len(id) == 0 {
		id = uuid.New().String()
	}

	nodeMap := make(map[string]*difymodels2.GraphNode)
	nodeDegreeMap := make(map[string]int)
	nodeStructureMap := make(map[string][]string)
	if workflow != nil {
		for _, node := range workflow.Graph.Nodes {
			nodeMap[node.Id] = node
		}

		edges := workflow.Graph.Edges
		for _, edge := range edges {
			nodeDegreeMap[edge.Target]++
			nodeStructureMap[edge.Source] = append(nodeStructureMap[edge.Source], edge.Target)
		}
	}
	return &WorkflowContext{
		UserId:            userId,
		RunId:             id,
		TaskId:            taskId,
		Workflow:          workflow,
		ProviderModels:    providerModels,
		PrivateKeyPath:    privateKeyPath,
		LlmLimiterManager: limiterutils.GetLlmLimiterManager(llmLimitMap),
		UserInputs:        userInputs,
		NodeExecMaps:      make(map[string]*NodeExecution),
		NodeMap:           nodeMap,
		NodeDegreeMap:     nodeDegreeMap,
		NodeStructureMap:  nodeStructureMap,
		CompletedNodeMap:  make(map[string]any),
		nodeBuilder:       nodeBuilder,
		__lastNodeId:      "",
	}
}

func (m *WorkflowContext) GetStartNode() base.BaseNode {
	for _, node := range m.Workflow.Graph.Nodes {
		if node.Data.Type == constant.Start.String() {
			return m.nodeBuilder.BuildNode(m, node)
		}
	}
	return nil
}

func (m *WorkflowContext) GetNextNodeToRun() base.BaseNode {
	if len(m.__lastNodeId) == 0 {
		return m.GetStartNode()
	}
	return m.GetNextNode(m.__lastNodeId)
}

func (m *WorkflowContext) SetNodeCompleted(nodeId string) {
	m.__lastNodeId = nodeId
	m.CompletedNodeMap[nodeId] = ""

	node, found := m.NodeMap[nodeId]
	if !found {
		return
	}
	if node.Data.IfElseData != nil && node.Data.IfElseData.Type == constant.IfElse.String() {
		m.setIfElseNodeCompleted(nodeId)
	} else {
		nextNodeIds := m.NodeStructureMap[nodeId]
		for _, nextNodeId := range nextNodeIds {
			m.NodeDegreeMap[nextNodeId]--
		}
	}
	klog.InfoS("NodeCompleted", "AppId", m.Workflow.AppId, "RunId", m.RunId, "NodeId", nodeId)
}

func (m *WorkflowContext) GetNextNode(lastNodeId string) base.BaseNode {
	node, found := m.NodeMap[lastNodeId]
	if !found {
		return nil
	}
	if node.Data.IfElseData != nil && node.Data.IfElseData.Type == constant.IfElse.String() {
		nextNodeMap := m.getIfElseNextNode(lastNodeId)
		if len(nextNodeMap) > 0 {
			for _, nextNode := range nextNodeMap {
				return nextNode // The rest of the nodes will be completed in the process
			}
		}
	}
	if node.Data.IterationData != nil && node.Data.IterationData.Type == constant.IterationStart.String() {
		return m.getIterationNextNode(lastNodeId)
	}
	var targetId string
	for nodeId, edgeDegree := range m.NodeDegreeMap {
		if _, found := m.CompletedNodeMap[nodeId]; !found {
			if edgeDegree == 0 {
				targetId = nodeId
				break
			}
		}
	}

	if len(targetId) != 0 {
		if nextNode, found := m.NodeMap[targetId]; found {
			return m.nodeBuilder.BuildNode(m, nextNode)
		}
	}
	return nil
}

func (m *WorkflowContext) GetWorkflowOutputs() (map[string]any, error) {
	for _, nodeExec := range m.NodeExecMaps {
		if nodeExec.NodeType == constant.End {
			return nodeExec.Outputs, nil
		}
	}
	return nil, errors.New("EndNode not exists")
}

// GetNodeOutputValue - keyId format '1728613287927.province'
func (m *WorkflowContext) GetNodeOutputValue(items []string) (any, error) {
	if len(items) < 2 {
		return nil, errors.New(fmt.Sprintf("InvalidKeyId items:%s", items))
	}

	if items[0] == "env" {
		return m.GetEnvVariables(items[1]), nil
	} else {
		nodeExec, found := m.NodeExecMaps[items[0]]
		if !found {
			return nil, errors.New(fmt.Sprintf("NodeExecMap:%s not exists", items[0]))
		}
		value, found := nodeExec.Outputs[items[1]]
		if !found {
			return nil, errors.New(fmt.Sprintf("nodeExec:%s not exists", items[0]))
		}
		if len(items) == 3 {
			result := value.(map[string]any)
			value = result[items[2]]
		}
		return value, nil
	}
}

func (m *WorkflowContext) GetNodeOutputValueByAny(valueSelector []any) (any, error) {
	selector := make([]string, 0)
	for _, item := range valueSelector {
		selector = append(selector, item.(string))
	}
	return m.GetNodeOutputValue(selector)
}

func (m *WorkflowContext) GetEnvVariables(key string) any {
	evnVariables := m.Workflow.EnvironmentVariables
	if len(evnVariables) == 0 {
		return nil
	}
	variableValue, found := evnVariables[key]
	if !found {
		return nil
	}
	variableInfo := variableValue.(map[string]any)

	valueType := variableInfo["value_type"]
	switch valueType {
	case "secret":
		encodeData := variableInfo["value"]
		decryptData, err := encryptutils.Decrypt(encodeData.(string), m.PrivateKeyPath, m.Workflow.TenantId)
		if err != nil {
			klog.ErrorS(err, "startNode decrypt variable error", "encodeData", encodeData)
			return nil
		}
		return decryptData
	case "number", "string":
		return variableInfo["value"]
	default:
		klog.ErrorS(nil, "env variables not found valueType ", valueType, " variableInfo ", variableInfo)
		return nil
	}
}

func (m *WorkflowContext) setIfElseNodeCompleted(nodeId string) {
	selectedNodeMap := m.getIfElseNextNode(nodeId)
	decriesDegreeIds := m.NodeStructureMap[nodeId]
	for len(decriesDegreeIds) > 0 {
		newDecreaseDegreeIds := make([]string, 0)
		for _, decriesDegreeId := range decriesDegreeIds {
			m.NodeDegreeMap[decriesDegreeId]--
			if m.NodeDegreeMap[decriesDegreeId] == 0 {
				if _, found := selectedNodeMap[decriesDegreeId]; !found {
					m.CompletedNodeMap[decriesDegreeId] = ""
					newDecreaseDegreeIds = append(newDecreaseDegreeIds, m.NodeStructureMap[decriesDegreeId]...)
				}
			}
		}
		decriesDegreeIds = newDecreaseDegreeIds
	}
}

func (m *WorkflowContext) getIfElseNextNode(lastNodeId string) map[string]base.BaseNode {
	targetIds := make([]string, 0)
	defaultTargetId := ""
	for _, edge := range m.Workflow.Graph.Edges {
		if edge.Source != lastNodeId {
			continue
		}
		if nextId := m.getIfElseSelectedId(lastNodeId, edge); nextId != "" {
			targetIds = append(targetIds, edge.Target)
			continue
		}
		if edge.SourceHandle == "false" { // if if-else node error, use the false edge as default
			defaultTargetId = edge.Target
		}
	}

	targetNodes := make(map[string]base.BaseNode)
	if len(targetIds) == 0 {
		if defaultTargetId != "" {
			targetNodes[defaultTargetId] = m.nodeBuilder.BuildNode(m, m.NodeMap[defaultTargetId])
			return targetNodes
		}
		return targetNodes
	}

	for _, targetId := range targetIds {
		if node, found := m.NodeMap[targetId]; found {
			targetNodes[targetId] = m.nodeBuilder.BuildNode(m, node)
		}
	}
	return targetNodes
}

func (m *WorkflowContext) getIfElseSelectedId(nodeId string, edge *difymodels2.GraphEdge) string {
	if nodeExec, exists := m.NodeExecMaps[nodeId]; exists {
		if fileOutput, exists := nodeExec.Outputs["selected_case_id"]; exists && fileOutput.(string) != "" {
			if edge.SourceHandle == fileOutput.(string) {
				return edge.Target
			}
		}
	}
	return ""
}

func (m *WorkflowContext) getIterationNextNode(lastNodeId string) base.BaseNode {
	m.SetNodeCompleted(lastNodeId)
	subNodes, foundSub := m.NodeStructureMap[lastNodeId]
	if foundSub {
		for _, subNodeId := range subNodes {
			if degree, found := m.NodeDegreeMap[subNodeId]; found && degree == 0 {
				if _, found := m.CompletedNodeMap[subNodeId]; !found {
					return m.nodeBuilder.BuildNode(m, m.NodeMap[subNodeId])
				}
			}
		}
	}
	return nil
}
