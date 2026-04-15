package nodes

import (
	"errors"
	"testing"

	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
	difymodels2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	dNodes "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels/nodes"
	context2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/logic/httpnode"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/logic/httpnode/requestmodle"
)

// fake runner implementing the interface
// renamed to avoid collision with other tests
type fakeHttpRunner struct {
	resp *requestmodle.ResponseData
	err  error
}

func (f *fakeHttpRunner) DoRequest() (*requestmodle.ResponseData, error) {
	return f.resp, f.err
}

func TestHttpRequestNode_RunNode_Success(t *testing.T) {
	orig := httpnode.NewHttpRequestRunnerFn
	defer func() { httpnode.NewHttpRequestRunnerFn = orig }()

	httpnode.NewHttpRequestRunnerFn = func(_ *dNodes.GraphHttpRequestNodeData, _ *context2.WorkflowContext) httpnode.HttpRequestRunnerInterface {
		return &fakeHttpRunner{resp: requestmodle.NewResponseData(200, map[string]string{"h": "v"}, "body-content", nil)}
	}

	ctx := &context2.WorkflowContext{
		RunId:    "run-id",
		Workflow: &difymodels2.Workflow{AppId: "app-1"},
	}
	graphNode := &difymodels2.GraphNode{Id: "n1", Data: &difymodels2.GraphNodeDataUnion{Type: constant.HttpRequest.String(), HttpRequestData: &dNodes.GraphHttpRequestNodeData{}}}
	node := NewHttpRequestNode(ctx, graphNode)
	nodeExec := context2.NewNodeExecution("app-1", graphNode.Id, graphNode.Id, ctx.RunId, constant.HttpRequest)

	if err := node.RunNode(nodeExec); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if nodeExec.Outputs == nil {
		t.Fatalf("expected outputs set")
	}
	if nodeExec.Outputs["body"] != "body-content" {
		t.Fatalf("unexpected body: %v", nodeExec.Outputs["body"])
	}
	if nodeExec.Outputs["status_code"] != 200 {
		t.Fatalf("unexpected status_code: %v", nodeExec.Outputs["status_code"])
	}
}

func TestHttpRequestNode_RunNode_Error(t *testing.T) {
	orig := httpnode.NewHttpRequestRunnerFn
	defer func() { httpnode.NewHttpRequestRunnerFn = orig }()

	httpnode.NewHttpRequestRunnerFn = func(_ *dNodes.GraphHttpRequestNodeData, _ *context2.WorkflowContext) httpnode.HttpRequestRunnerInterface {
		return &fakeHttpRunner{resp: nil, err: errors.New("fail")}
	}

	ctx := &context2.WorkflowContext{RunId: "run-id", Workflow: &difymodels2.Workflow{AppId: "app-1"}}
	graphNode := &difymodels2.GraphNode{Id: "n2", Data: &difymodels2.GraphNodeDataUnion{Type: constant.HttpRequest.String(), HttpRequestData: &dNodes.GraphHttpRequestNodeData{}}}
	node := NewHttpRequestNode(ctx, graphNode)
	nodeExec := context2.NewNodeExecution("app-1", graphNode.Id, graphNode.Id, ctx.RunId, constant.HttpRequest)

	if err := node.RunNode(nodeExec); err == nil {
		t.Fatalf("expected error, got nil")
	}
}
