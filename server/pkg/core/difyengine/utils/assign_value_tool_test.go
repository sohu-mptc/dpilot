package utils

import (
	"strings"
	"testing"

	context2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
)

func TestAssignValue_StringAndFloat(t *testing.T) {
	ctx := &context2.WorkflowContext{
		NodeExecMaps: make(map[string]*context2.NodeExecution),
	}
	ctx.NodeExecMaps["n1"] = &context2.NodeExecution{Outputs: map[string]any{"name": "alice", "age": float64(30)}}

	in := "hello {{#n1.name#}} age {{#n1.age#}}"
	out, err := AssignValue(ctx, in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out != "hello alice age 30" {
		t.Fatalf("unexpected output: %s", out)
	}
}

func TestAssignValue_NoPlaceholder(t *testing.T) {
	ctx := &context2.WorkflowContext{}
	in := "no placeholders here"
	out, err := AssignValue(ctx, in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out != in {
		t.Fatalf("expected identical output, got: %s", out)
	}
}

func TestAssignValue_ErrorFromContext(t *testing.T) {
	ctx := &context2.WorkflowContext{NodeExecMaps: make(map[string]*context2.NodeExecution)}
	// no node added, so lookup should fail
	in := "value {{#missing.key#}}"
	_, err := AssignValue(ctx, in)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}

func TestAssignValue_OtherType(t *testing.T) {
	ctx := &context2.WorkflowContext{NodeExecMaps: make(map[string]*context2.NodeExecution)}
	ctx.NodeExecMaps["n2"] = &context2.NodeExecution{Outputs: map[string]any{"data": map[string]any{"k": "v"}}}
	in := "obj {{#n2.data#}}"
	out, err := AssignValue(ctx, in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// map type is marshaled to JSON format
	if out == "" || !strings.Contains(out, "{\"k\":\"v\"}") {
		t.Fatalf("unexpected output for map type: %s", out)
	}
}
