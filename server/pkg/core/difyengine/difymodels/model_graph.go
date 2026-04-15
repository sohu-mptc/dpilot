package difymodels

import (
	"encoding/json"

	nodes2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels/nodes"
)

type GraphNodeDataUnion struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Desc     string `json:"desc"`
	Selected bool   `json:"selected"`

	StartData              *nodes2.GraphStartNodeData          `json:"-"`
	EndData                *nodes2.GraphEndNodeData            `json:"-"`
	CodeData               *nodes2.GraphCodeNodeData           `json:"-"`
	LlmData                *nodes2.GraphLlmNodeData            `json:"-"`
	HttpRequestData        *nodes2.GraphHttpRequestNodeData    `json:"-"`
	IfElseData             *nodes2.GraphIfElseNodeData         `json:"-"`
	VariableAggregatorData *nodes2.GraphVariableAggregatorData `json:"-"`
	IterationData          *nodes2.GraphIterationNodeData      `json:"-"`
	ToolNodeData           *nodes2.GraphToolNodeData           `json:"-"`
	ListOperatorData       *nodes2.GraphListOperatorNodeData   `json:"-"`
}

// UnmarshalJSON MarshalJSON implements the json.Marshal interface for GraphNodeDataUnion.
func (d *GraphNodeDataUnion) UnmarshalJSON(data []byte) error {
	type Alias GraphNodeDataUnion
	var alias Alias

	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}

	d.Type = alias.Type
	d.Title = alias.Title
	d.Selected = alias.Selected

	switch alias.Type {
	case "start":
		var outputs nodes2.GraphStartNodeData
		if err := json.Unmarshal(data, &outputs); err != nil {
			return err
		}
		d.StartData = &outputs
	case "end":
		var outputs nodes2.GraphEndNodeData
		if err := json.Unmarshal(data, &outputs); err != nil {
			return err
		}
		d.EndData = &outputs
	case "code":
		var outputs nodes2.GraphCodeNodeData
		if err := json.Unmarshal(data, &outputs); err != nil {
			return err
		}
		d.CodeData = &outputs
	case "llm":
		var outputs nodes2.GraphLlmNodeData
		if err := json.Unmarshal(data, &outputs); err != nil {
			return err
		}
		d.LlmData = &outputs
	case "http-request":
		var outputs nodes2.GraphHttpRequestNodeData
		if err := json.Unmarshal(data, &outputs); err != nil {
			return err
		}
		d.HttpRequestData = &outputs
	case "if-else":
		var outputs nodes2.GraphIfElseNodeData
		if err := json.Unmarshal(data, &outputs); err != nil {
			return err
		}
		d.IfElseData = &outputs
	case "variable-aggregator":
		var outputs nodes2.GraphVariableAggregatorData
		if err := json.Unmarshal(data, &outputs); err != nil {
			return err
		}
		d.VariableAggregatorData = &outputs
	case "iteration", "iteration-start":
		var outputs nodes2.GraphIterationNodeData
		if err := json.Unmarshal(data, &outputs); err != nil {
			return err
		}
		d.IterationData = &outputs
	case "tool":
		var outputs nodes2.GraphToolNodeData
		if err := json.Unmarshal(data, &outputs); err != nil {
			return err
		}
		d.ToolNodeData = &outputs
	case "list-operator":
		var outputs nodes2.GraphListOperatorNodeData
		if err := json.Unmarshal(data, &outputs); err != nil {
			return err
		}
		d.ListOperatorData = &outputs
	}

	return nil
}

type GraphNode struct {
	Id   string              `json:"id"`
	Type string              `json:"type"`
	Data *GraphNodeDataUnion `json:"data"`
}

type GraphEdgeData struct {
	SourceType    string `json:"sourceType"`
	TargetType    string `json:"targetType"`
	IsInIteration bool   `json:"isInIteration"`
}

type GraphEdge struct {
	Id           string         `json:"id"`
	Type         string         `json:"type"`
	Title        string         `json:"title"`
	Source       string         `json:"source"`
	SourceHandle string         `json:"sourceHandle"`
	Target       string         `json:"target"`
	TargetHandle string         `json:"targetHandle"`
	Data         *GraphEdgeData `json:"data"`
}

type GraphModel struct {
	Nodes []*GraphNode `json:"nodes"`
	Edges []*GraphEdge `json:"edges"`
}
