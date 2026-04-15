package nodes

import (
	"encoding/json"
	"strings"
	"testing"

	difymodels2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	context2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
)

const startNodeTestGraphJSON = `{
  "nodes": [
    {
      "id": "1775113293375",
      "type": "custom",
      "data": {
        "variables": [
          {
            "variable": "id",
            "label": "id",
            "type": "number",
            "max_length": 48,
            "required": true,
            "options": [],
            "placeholder": "",
            "default": "",
            "hint": ""
          },
          {
            "variable": "content",
            "label": "content",
            "type": "text-input",
            "max_length": 256,
            "required": true,
            "options": [],
            "placeholder": "",
            "default": "",
            "hint": ""
          },
          {
            "variable": "should_fail",
            "label": "should_fail",
            "type": "checkbox",
            "max_length": 48,
            "required": true,
            "options": [],
            "placeholder": "",
            "default": "",
            "hint": ""
          }
        ],
        "type": "start",
        "title": "用户输入",
        "selected": false
      }
    },
    {
      "id": "1775113307497",
      "type": "custom",
      "data": {
        "code": "def main(id: int, should_fail: bool):\n    result = id\n    if should_fail:\n        result = id / 0\n    return {\n        \"result\": result,\n    }",
        "code_language": "python3",
        "variables": [
          {
            "variable": "id",
            "value_selector": [
              "1775113293375",
              "id"
            ],
            "value_type": "number"
          },
          {
            "variable": "should_fail",
            "value_selector": [
              "1775113293375",
              "should_fail"
            ],
            "value_type": "boolean"
          }
        ],
        "outputs": {
          "result": {
            "type": "number",
            "children": null
          }
        },
        "type": "code",
        "title": "代码执行",
        "selected": false
      }
    },
    {
      "id": "1775113314514",
      "type": "custom",
      "data": {
        "outputs": [
          {
            "variable": "result",
            "value_selector": [
              "1775113307497",
              "result"
            ],
            "value_type": "number"
          }
        ],
        "type": "end",
        "title": "输出",
        "selected": false
      }
    }
  ],
  "edges": [
    {
      "id": "1775113293375-source-1775113307497-target",
      "type": "custom",
      "source": "1775113293375",
      "sourceHandle": "source",
      "target": "1775113307497",
      "targetHandle": "target",
      "data": {
        "sourceType": "start",
        "targetType": "code",
        "isInIteration": false,
        "isInLoop": false
      },
      "zIndex": 0
    },
    {
      "id": "1775113307497-source-1775113314514-target",
      "type": "custom",
      "source": "1775113307497",
      "sourceHandle": "source",
      "target": "1775113314514",
      "targetHandle": "target",
      "data": {
        "sourceType": "code",
        "targetType": "end",
        "isInIteration": false,
        "isInLoop": false
      },
      "zIndex": 0
    }
  ],
  "viewport": {
    "x": 75,
    "y": 142,
    "zoom": 1
  }
}`

func loadStartNodeTestGraph(t *testing.T) *difymodels2.GraphModel {
	t.Helper()

	var graph difymodels2.GraphModel
	if err := json.Unmarshal([]byte(startNodeTestGraphJSON), &graph); err != nil {
		t.Fatalf("failed to unmarshal graph json: %v", err)
	}
	return &graph
}

func findStartGraphNode(t *testing.T, graph *difymodels2.GraphModel) *difymodels2.GraphNode {
	t.Helper()

	for _, node := range graph.Nodes {
		if node.Data != nil && node.Data.Type == "start" {
			return node
		}
	}
	t.Fatal("start node not found in test graph")
	return nil
}

func newStartNodeTestContext(graph *difymodels2.GraphModel, userInputs map[string]any) *context2.WorkflowContext {
	workflow := &difymodels2.Workflow{
		AppId: "app-start-node-test",
		Graph: graph,
	}
	return context2.NewGraphContext("user1", "run1", "", 0, nil, userInputs, workflow, nil, NewNodeBuilderImpl())
}

func TestStartNode_RunNode_SupportsCheckboxInput(t *testing.T) {
	graph := loadStartNodeTestGraph(t)
	startGraphNode := findStartGraphNode(t, graph)
	ctx := newStartNodeTestContext(graph, map[string]any{
		"id":          int64(123),
		"content":     "hello",
		"should_fail": true,
	})

	node := NewStartNode(ctx, startGraphNode)
	nodeExec := context2.NewNodeExecution(ctx.Workflow.AppId, startGraphNode.Id, startGraphNode.Data.Title, ctx.RunId, node.nodeType)

	if err := node.RunNode(nodeExec); err != nil {
		t.Fatalf("RunNode returned unexpected error: %v", err)
	}

	if got, ok := nodeExec.Outputs["should_fail"]; !ok {
		t.Fatalf("expected should_fail in outputs, got %v", nodeExec.Outputs)
	} else if boolValue, ok := got.(bool); !ok || !boolValue {
		t.Fatalf("expected should_fail=true(bool), got %#v", got)
	}
}

func TestStartNode_GetInputs_CheckboxTypeMismatch(t *testing.T) {
	graph := loadStartNodeTestGraph(t)
	startGraphNode := findStartGraphNode(t, graph)
	ctx := newStartNodeTestContext(graph, map[string]any{
		"id":          int64(123),
		"content":     "hello",
		"should_fail": "true",
	})

	node := NewStartNode(ctx, startGraphNode)

	_, err := node.getInputs()
	if err == nil {
		t.Fatal("expected type mismatch error, got nil")
	}
	if !strings.Contains(err.Error(), "parameter type not match") {
		t.Fatalf("expected parameter type mismatch error, got %v", err)
	}
}

func TestStartNode_GetInputs_CheckboxAcceptsInt64One(t *testing.T) {
	graph := loadStartNodeTestGraph(t)
	startGraphNode := findStartGraphNode(t, graph)
	ctx := newStartNodeTestContext(graph, map[string]any{
		"id":          int64(123),
		"content":     "hello",
		"should_fail": int64(1),
	})

	node := NewStartNode(ctx, startGraphNode)

	inputs, err := node.getInputs()
	if err != nil {
		t.Fatalf("getInputs returned unexpected error: %v", err)
	}

	if got, ok := inputs["should_fail"]; !ok {
		t.Fatalf("expected should_fail in inputs, got %v", inputs)
	} else if boolValue, ok := got.(bool); !ok || !boolValue {
		t.Fatalf("expected should_fail=true(bool), got %#v", got)
	}
}

func TestStartNode_GetInputs_CheckBoxMissingUsesFalseDefault(t *testing.T) {
	graph := loadStartNodeTestGraph(t)
	startGraphNode := findStartGraphNode(t, graph)

	for _, variable := range startGraphNode.Data.StartData.Variables {
		if variable.Variable == "should_fail" {
			variable.Type = "check_box"
			variable.Required = false
		}
	}

	ctx := newStartNodeTestContext(graph, map[string]any{
		"id":      int64(123),
		"content": "hello",
	})

	node := NewStartNode(ctx, startGraphNode)

	inputs, err := node.getInputs()
	if err != nil {
		t.Fatalf("getInputs returned unexpected error: %v", err)
	}

	if got, ok := inputs["should_fail"]; !ok {
		t.Fatalf("expected should_fail in inputs, got %v", inputs)
	} else if boolValue, ok := got.(bool); !ok || boolValue {
		t.Fatalf("expected should_fail=false(bool), got %#v", got)
	}
}