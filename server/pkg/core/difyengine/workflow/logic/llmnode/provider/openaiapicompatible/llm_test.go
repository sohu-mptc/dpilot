package openaiapicompatible

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels/nodes"
	context2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
	models2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/logic/llmnode/provider/openaiapicompatible/models"
)

func makeCtx() *context2.WorkflowContext {
	return &context2.WorkflowContext{
		RunId: "run-1",
		Workflow: &difymodels.Workflow{
			AppId: "app-123",
		},
	}
}

func TestGetRequestId(t *testing.T) {
	ctx := makeCtx()
	m := &OpenaiApiCompatible{ctx: ctx}
	id := m.getRequestId()
	if !strings.Contains(id, ctx.Workflow.AppId) || !strings.Contains(id, ctx.RunId) {
		t.Fatalf("unexpected request id: %s", id)
	}
}

func TestGetUrlModes(t *testing.T) {
	ctx := makeCtx()
	m := &OpenaiApiCompatible{ctx: ctx}

	// chat mode with trailing slash
	enc := &models2.EncryptedConfig{Mode: "chat", Endpoint: "https://api.example.com/"}
	u, err := m.getUrl(enc)
	if err != nil {
		t.Fatalf("getUrl(chat) error: %v", err)
	}
	if u != "https://api.example.com/chat/completions" {
		t.Fatalf("unexpected chat url: %s", u)
	}

	// completion mode without trailing slash
	enc = &models2.EncryptedConfig{Mode: "completion", Endpoint: "https://api.example.com"}
	u, err = m.getUrl(enc)
	if err != nil {
		t.Fatalf("getUrl(completion) error: %v", err)
	}
	if u != "https://api.example.com/completions" {
		t.Fatalf("unexpected completion url: %s", u)
	}

	// unsupported mode should return error
	enc = &models2.EncryptedConfig{Mode: "unknown", Endpoint: "https://x"}
	_, err = m.getUrl(enc)
	if err == nil {
		t.Fatalf("expected error for unsupported mode")
	}
}

func TestGetParam_AssistantTrimAndVision(t *testing.T) {
	ctx := makeCtx()
	// prepare node output for vision
	nodeId := "node-1"
	ctx.NodeExecMaps = make(map[string]*context2.NodeExecution)
	// the value expected by getParam is a JSON array string of URLs
	ctx.NodeExecMaps[nodeId] = &context2.NodeExecution{Outputs: map[string]any{"pics": "[\"https://i.example/1.png\", \"https://i.example/2.png\"]"}}

	llm := &nodes.GraphLlmNodeData{
		Model: &nodes.GraphLlmNodeDataModel{Name: "mymodel", CompletionParams: map[string]any{"max_tokens": 5}},
		PromptTemplate: []*nodes.GraphLlmNodeDataPromptTemplateItem{
			{Role: "user", Text: "hello user"},
			{Role: "assistant", Text: "assistant text that should be trimmed"},
		},
		Vision: &nodes.GraphLlmNodeVision{Enabled: true, Configs: &nodes.GraphLlmNodeDataVisionConfigs{VariableSelector: []string{nodeId, "pics"}}},
	}
	m := &OpenaiApiCompatible{ctx: ctx, llmConfig: llm}
	paramStr, err := m.getParam()
	if err != nil {
		t.Fatalf("getParam error: %v", err)
	}
	// parse back to map
	var parsed map[string]any
	if err := json.Unmarshal([]byte(paramStr), &parsed); err != nil {
		t.Fatalf("unmarshal param failed: %v, raw:%s", err, paramStr)
	}
	if parsed["model"] != "mymodel" {
		t.Fatalf("model not set in param: %v", parsed["model"])
	}
	if parsed["stream"] != true {
		t.Fatalf("stream not true")
	}
	msgs, ok := parsed["messages"].([]any)
	if !ok {
		t.Fatalf("messages missing or wrong type")
	}
	// assistant message is present (since vision message is appended after), so expect 3 messages: user, assistant, vision
	if len(msgs) != 3 {
		t.Fatalf("unexpected messages length: %d, msgs:%v", len(msgs), msgs)
	}
	// check vision message structure (last message)
	visionMsg := msgs[2].(map[string]any)
	if visionMsg["role"] != "user" {
		t.Fatalf("vision message role unexpected: %v", visionMsg["role"])
	}
	content := visionMsg["content"].([]any)
	if len(content) != 2 {
		t.Fatalf("vision content length unexpected: %d", len(content))
	}
}

func TestDoRequestAndGetResult_HappyPath(t *testing.T) {
	ctx := makeCtx()
	m := &OpenaiApiCompatible{ctx: ctx}

	// prepare a test httptest server that streams two data: lines then closes
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		flusher, _ := w.(http.Flusher)
		w.Header().Set("Content-Type", "text/event-stream")
		// first chunk: usage only
		cc1 := models2.ChatCompletion{ID: "1", Usage: &models2.Usage{CompletionTokens: 1, PromptTokens: 2, TotalTokens: 3}}
		b1, _ := json.Marshal(cc1)
		fmt.Fprintf(w, "data:%s\n", string(b1))
		flusher.Flush()

		// second chunk: actual content with stop
		cc2 := models2.ChatCompletion{ID: "2", Choices: []models2.Choice{{Index: 0, Delta: models2.Delta{Content: "hello"}, FinishReason: "stop"}}}
		b2, _ := json.Marshal(cc2)
		fmt.Fprintf(w, "data:%s\n", string(b2))
		flusher.Flush()
	}))
	defer srv.Close()

	url := srv.URL + "/chat/completions"
	param := `{"model":"m","stream":true}`
	comps, err := m.doRequest(url, param, "test-api-key")
	if err != nil {
		t.Fatalf("doRequest error: %v", err)
	}
	res, usage, err := m.getResult(comps)
	if err != nil {
		t.Fatalf("getResult error: %v", err)
	}
	if res != "hello" {
		t.Fatalf("unexpected result: %s", res)
	}
	if usage == nil || usage.TotalTokens != 3 {
		t.Fatalf("usage missing or wrong: %v", usage)
	}
}

func TestDoRequest_Non200(t *testing.T) {
	ctx := makeCtx()
	m := &OpenaiApiCompatible{ctx: ctx}
	// server returns 500
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("fail"))
	}))
	defer srv.Close()

	url := srv.URL + "/completions"
	_, err := m.doRequest(url, `{"model":"m"}`, "k")
	if err == nil {
		t.Fatalf("expected error for non-200 response")
	}
}

func TestGetResult_ErrorParsing(t *testing.T) {
	ctx := makeCtx()
	m := &OpenaiApiCompatible{ctx: ctx}
	// prepare ChatCompletion with Error.Error being a JSON string
	errDetail := models2.ErrorDetail{Error: models2.ErrorMsg{Param: "p", Code: "c"}}
	errBytes, _ := json.Marshal(errDetail)
	cc := &models2.ChatCompletion{Error: &models2.Error{Error: string(errBytes)}}
	res, usage, err := m.getResult([]*models2.ChatCompletion{cc})
	if err != nil {
		t.Fatalf("getResult should not return go error when LLM reports error: %v", err)
	}
	if usage != nil {
		t.Fatalf("usage should be nil when error present")
	}
	if !strings.Contains(res, "p:c") {
		t.Fatalf("unexpected error result: %s", res)
	}
}
