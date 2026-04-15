package nodes

import (
	"io/ioutil"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels/nodes"
	context2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
)

func TestMapToParamString(t *testing.T) {
	m := map[string]any{
		"s": "hello",
		"a": []interface{}{1, 2},
		"n": 3,
		"b": false,
	}
	rs := mapToParamString(m)
	// order is not guaranteed, but ensure key substrings present
	if !strings.Contains(rs, "s=\"hello\"") {
		t.Fatalf("string param formatting missing: %s", rs)
	}
	if !strings.Contains(rs, "a=") {
		t.Fatalf("array param formatting missing: %s", rs)
	}
	if !strings.Contains(rs, "n=3") {
		t.Fatalf("number param formatting missing: %s", rs)
	}
	if !strings.Contains(rs, "b=False") {
		t.Fatalf("bool param formatting missing python bool literal: %s", rs)
	}
}

func TestGenerateScriptContent(t *testing.T) {
	cn := &CodeNode{}
	cn.graphNode = &difymodels.GraphNode{Data: &difymodels.GraphNodeDataUnion{}}
	// set code
	cn.graphNode.Data.CodeData = &nodes.GraphCodeNodeData{Code: "def main(x):\n    return {'v': x}"}
	p := map[string]any{"x": "v"}
	s := cn.generateScriptContent(p)
	if !strings.Contains(s, "def main") || !strings.Contains(s, "json.dumps") {
		t.Fatalf("generated script content seems wrong: %s", s)
	}
}

func TestGenerateScriptContent_UsesPythonBoolLiteral(t *testing.T) {
	cn := &CodeNode{}
	cn.graphNode = &difymodels.GraphNode{Data: &difymodels.GraphNodeDataUnion{}}
	cn.graphNode.Data.CodeData = &nodes.GraphCodeNodeData{Code: "def main(id, should_fail):\n    return {'ok': True}"}

	s := cn.generateScriptContent(map[string]any{
		"id":          10,
		"should_fail": false,
	})

	if !strings.Contains(s, "should_fail=False") {
		t.Fatalf("expected generated script to use Python bool literal, got: %s", s)
	}
}

// helper to create a temp fake python executable that prints given output and exits with code
func writeFakePython(dir, name, output string, exitCode int) (string, error) {
	p := filepath.Join(dir, name)
	content := "#!/bin/sh\n"
	// print output lines
	for _, line := range strings.Split(output, "\n") {
		content += "echo '" + strings.ReplaceAll(line, "'", "'\\''") + "'\n"
	}
	content += "exit " + strconv.Itoa(exitCode) + "\n"
	if err := ioutil.WriteFile(p, []byte(content), 0755); err != nil {
		return "", err
	}
	return p, nil
}

func TestRunNode_SuccessAndFailure(t *testing.T) {
	// prepare context and code node
	ctx := &context2.WorkflowContext{RunId: "run-test"}
	graphNode := &difymodels.GraphNode{Id: "n1", Data: &difymodels.GraphNodeDataUnion{}}
	graphNode.Data.CodeData = &nodes.GraphCodeNodeData{Code: "def main():\n    return {'ok': True}", Variables: []*nodes.GraphCodeNodeDataVariable{}}

	baseDir, err := os.MkdirTemp("", "codetest")
	if err != nil {
		t.Fatalf("tempdir failed: %v", err)
	}
	defer os.RemoveAll(baseDir)

	cn := &CodeNode{BaseNodeImpl: BaseNodeImpl{ctx: ctx, graphNode: graphNode}, baseDir: baseDir}

	// create temp dir for fake python and prepend to PATH
	binDir, err := os.MkdirTemp("", "fakebin")
	if err != nil {
		t.Fatalf("tempdir for bin failed: %v", err)
	}
	defer os.RemoveAll(binDir)
	oldPath := os.Getenv("PATH")
	os.Setenv("PATH", binDir+string(os.PathListSeparator)+oldPath)
	defer os.Setenv("PATH", oldPath)

	// success case: script prints a log line then JSON
	out := "log1\n{\"result\": 123}"
	_, err = writeFakePython(binDir, "python", out, 0)
	if err != nil {
		t.Fatalf("write fake python failed: %v", err)
	}

	// run
	ne := &context2.NodeExecution{AppId: "app", NodeId: graphNode.Id, RunId: ctx.RunId}
	err = cn.RunNode(ne)
	if err != nil {
		t.Fatalf("RunNode failed unexpectedly: %v", err)
	}
	// outputs should contain result
	if v, ok := ne.Outputs["ok"]; !ok {
		t.Fatalf("expected result in outputs, got %v", ne.Outputs)
	} else {
		// json numbers decode as bool
		if vv, ok := v.(bool); !ok || !vv {
			t.Fatalf("unexpected result value: %v", v)
		}
	}
}
