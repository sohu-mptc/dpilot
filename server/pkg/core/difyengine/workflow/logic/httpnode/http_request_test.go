package httpnode

import (
	"bytes"
	"encoding/json"
	"io"
	"io/ioutil"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels/nodes"
	context2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
	"github.com/sohu-mptc/dpilot/server/pkg/utils/httputils"
)

func TestBuildUrl_CopyAndReplace(t *testing.T) {
	// prepare context and node execution for placeholder
	ctx := &context2.WorkflowContext{NodeExecMaps: map[string]*context2.NodeExecution{}}
	ctx.NodeExecMaps["n1"] = &context2.NodeExecution{Outputs: map[string]any{"host": "example.com"}}

	node := &nodes.GraphHttpRequestNodeData{Url: "https://{{#n1.host#}}/api"}
	m := NewHttpRequestRunner(node, ctx)

	got := m.buildUrl(node.Url)
	if got != "https://example.com/api" {
		t.Fatalf("buildUrl replacement failed, got %q", got)
	}

	// unresolved placeholder should return empty string
	node.Url = "https://{{#n1.noexist#}}/api"
	m.requestParams = node
	got = m.buildUrl(node.Url)
	if got != "" {
		t.Fatalf("expected empty string for unresolved placeholder, got %q", got)
	}
}

func TestBuildParams_BasicAndError(t *testing.T) {
	ctx := &context2.WorkflowContext{NodeExecMaps: map[string]*context2.NodeExecution{}}
	node := &nodes.GraphHttpRequestNodeData{Params: "k:v\nfoo:bar"}
	m := NewHttpRequestRunner(node, ctx)
	req, _ := http.NewRequest("GET", "http://x", nil)
	if err := m.buildParams(req); err != nil {
		t.Fatalf("buildParams returned error: %v", err)
	}
	if !strings.Contains(req.URL.RawQuery, "k=v") || !strings.Contains(req.URL.RawQuery, "foo=bar") {
		t.Fatalf("unexpected RawQuery: %q", req.URL.RawQuery)
	}

	// invalid param line
	node.Params = "badline"
	m.requestParams = node
	req, _ = http.NewRequest("GET", "http://x", nil)
	if err := m.buildParams(req); err == nil {
		t.Fatalf("expected error for invalid param line")
	}
}

func TestBuildHeaders_BasicAndError(t *testing.T) {
	ctx := &context2.WorkflowContext{NodeExecMaps: map[string]*context2.NodeExecution{}}
	node := &nodes.GraphHttpRequestNodeData{Headers: "X:1\nY:2"}
	m := NewHttpRequestRunner(node, ctx)
	req, _ := http.NewRequest("GET", "http://x", nil)
	if err := m.buildHeaders(req); err != nil {
		t.Fatalf("buildHeaders returned error: %v", err)
	}
	if req.Header.Get("X") != "1" || req.Header.Get("Y") != "2" {
		t.Fatalf("headers not set correctly: %v", req.Header)
	}

	// invalid header
	node.Headers = "badheader"
	m.requestParams = node
	req, _ = http.NewRequest("GET", "http://x", nil)
	if err := m.buildHeaders(req); err == nil {
		t.Fatalf("expected error for invalid header")
	}
}

func TestBuildAuth_ApiKeyModes(t *testing.T) {
	ctx := &context2.WorkflowContext{NodeExecMaps: map[string]*context2.NodeExecution{}}
	m := NewHttpRequestRunner(&nodes.GraphHttpRequestNodeData{}, ctx)
	req, _ := http.NewRequest("GET", "http://x", nil)

	// non api-key authorization should be fine (avoid nil)
	m.requestParams.Authorization = &nodes.GraphHttpRequestAuthorization{Type: "none"}
	if err := m.buildAuth(req); err != nil {
		t.Fatalf("buildAuth with non-api-key auth returned error: %v", err)
	}

	// api-key with nil config
	m.requestParams.Authorization = &nodes.GraphHttpRequestAuthorization{Type: "api-key", Config: nil}
	if err := m.buildAuth(req); err == nil {
		t.Fatalf("expected error for nil config")
	}

	// api-key with empty apikey
	m.requestParams.Authorization = &nodes.GraphHttpRequestAuthorization{Type: "api-key", Config: &nodes.AuthorizationData{ApiKey: ""}}
	if err := m.buildAuth(req); err == nil {
		t.Fatalf("expected error for empty api key")
	}

	// bearer
	m.requestParams.Authorization = &nodes.GraphHttpRequestAuthorization{Type: "api-key", Config: &nodes.AuthorizationData{ApiKey: "tok", Type: "bearer"}}
	if err := m.buildAuth(req); err != nil {
		t.Fatalf("buildAuth bearer failed: %v", err)
	}
	if req.Header.Get("Authorization") != "Bearer tok" {
		t.Fatalf("unexpected auth header: %v", req.Header.Get("Authorization"))
	}

	// custom
	req, _ = http.NewRequest("GET", "http://x", nil)
	m.requestParams.Authorization = &nodes.GraphHttpRequestAuthorization{Type: "api-key", Config: &nodes.AuthorizationData{ApiKey: "ctok", Type: "custom", Header: "X-C"}}
	if err := m.buildAuth(req); err != nil {
		t.Fatalf("buildAuth custom failed: %v", err)
	}
	if req.Header.Get("X-C") != "ctok" {
		t.Fatalf("unexpected custom header: %v", req.Header.Get("X-C"))
	}
}

func TestGetTimeout(t *testing.T) {
	ctx := &context2.WorkflowContext{NodeExecMaps: map[string]*context2.NodeExecution{}}
	node := &nodes.GraphHttpRequestNodeData{}
	m := NewHttpRequestRunner(node, ctx)

	// default when Timeout nil
	if got := m.getTimeout(); got <= 0 {
		t.Fatalf("unexpected default timeout %d", got)
	}

	// set connect
	node.Timeout = &nodes.GraphHttpRequestTimeoutDate{Connect: 5}
	m.requestParams = node
	if got := m.getTimeout(); got != 5 {
		t.Fatalf("expected 5 got %d", got)
	}

	// set max connect when connect == 0
	node.Timeout = &nodes.GraphHttpRequestTimeoutDate{Connect: 0, MaxConnectTimeout: 7}
	m.requestParams = node
	if got := m.getTimeout(); got != 7 {
		t.Fatalf("expected 7 got %d", got)
	}
}

func TestDownloadBinaryDataAndWriteFile(t *testing.T) {
	// Disable SSRF protection for testing
	oldSSRFProtection := httputils.DisableSSRFProtection
	httputils.DisableSSRFProtection = true
	defer func() {
		httputils.DisableSSRFProtection = oldSSRFProtection
	}()

	// create a test server that serves binary
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		w.Write([]byte("binary-content"))
	}))
	defer ts.Close()

	// downloadBinaryData should fetch the bytes
	b, err := downloadBinaryData(ts.URL)
	if err != nil {
		t.Fatalf("downloadBinaryData error: %v", err)
	}
	if string(b) != "binary-content" {
		t.Fatalf("unexpected bytes: %q", string(b))
	}

	// test writeFile writes a form file into multipart writer
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fileMap := map[string]any{"url": ts.URL, "filename": "f.bin"}
	if err := writeFile(w, fileMap, "file"); err != nil {
		t.Fatalf("writeFile error: %v", err)
	}
	// must be able to close
	w.Close()
	// basic sanity: boundary present
	if !strings.Contains(w.FormDataContentType(), "multipart/form-data") {
		t.Fatalf("unexpected content type: %s", w.FormDataContentType())
	}
}

func TestBuildBody_VariousTypes(t *testing.T) {
	// Disable SSRF protection for testing
	oldSSRFProtection := httputils.DisableSSRFProtection
	httputils.DisableSSRFProtection = true
	defer func() {
		httputils.DisableSSRFProtection = oldSSRFProtection
	}()

	// form-data fields-only
	ctx := &context2.WorkflowContext{NodeExecMaps: map[string]*context2.NodeExecution{}}
	node := &nodes.GraphHttpRequestNodeData{Body: &nodes.GraphHttpRequestBodyData{Type: "form-data", Data: []nodes.GraphHttpRequestBodyDateInner{{Key: "k", Value: "v", Type: "text"}}}}
	m := NewHttpRequestRunner(node, ctx)
	req, _ := http.NewRequest("POST", "http://x", nil)
	if err := m.buildBody(req); err != nil {
		t.Fatalf("buildBody form-data error: %v", err)
	}
	ct := req.Header.Get("Content-Type")
	if !strings.HasPrefix(ct, "multipart/form-data") {
		t.Fatalf("expected multipart content-type, got %q", ct)
	}

	// x-www-form-urlencoded
	node.Body.Type = "x-www-form-urlencoded"
	node.Body.Data = []nodes.GraphHttpRequestBodyDateInner{{Key: "a", Value: "1"}, {Key: "b", Value: "2"}}
	req, _ = http.NewRequest("POST", "http://x", nil)
	if err := m.buildBody(req); err != nil {
		t.Fatalf("buildBody form-urlencoded error: %v", err)
	}
	if req.Header.Get("Content-Type") != "application/x-www-form-urlencoded" {
		t.Fatalf("unexpected content-type %q", req.Header.Get("Content-Type"))
	}
	bodyBytes, _ := io.ReadAll(req.Body)
	if !strings.Contains(string(bodyBytes), "a=1") || !strings.Contains(string(bodyBytes), "b=2") {
		t.Fatalf("unexpected body %q", string(bodyBytes))
	}

	// json object
	node.Body.Type = "json"
	node.Body.Data = []nodes.GraphHttpRequestBodyDateInner{{Value: "{\"x\":1}"}}
	req, _ = http.NewRequest("POST", "http://x", nil)
	if err := m.buildBody(req); err != nil {
		t.Fatalf("buildBody json error: %v", err)
	}
	if req.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("unexpected ct %q", req.Header.Get("Content-Type"))
	}
	b, _ := io.ReadAll(req.Body)
	if string(b) != "{\"x\":1}" {
		t.Fatalf("unexpected json body %q", string(b))
	}

	// raw-text
	node.Body.Type = "raw-text"
	node.Body.Data = []nodes.GraphHttpRequestBodyDateInner{{Value: "plain"}}
	req, _ = http.NewRequest("POST", "http://x", nil)
	if err := m.buildBody(req); err != nil {
		t.Fatalf("buildBody raw-text error: %v", err)
	}
	if req.Header.Get("Content-Type") != "text/plain" {
		t.Fatalf("unexpected ct %q", req.Header.Get("Content-Type"))
	}
	b, _ = io.ReadAll(req.Body)
	if string(b) != "plain" {
		t.Fatalf("unexpected raw body %q", string(b))
	}

	// binary: use httptest server to serve bytes and place URL into ctx.NodeExecMaps output
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		w.Write([]byte("BINARY"))
	}))
	defer ts.Close()

	node.Body.Type = "binary"
	// file field expects File []string with [nodeId, key]
	node.Body.Data = []nodes.GraphHttpRequestBodyDateInner{{File: []string{"n1", "f"}}}
	m.requestParams = node
	// put JSON string in node execution outputs
	fileJson, _ := json.Marshal(map[string]any{"url": ts.URL, "filename": "file.bin"})
	ctx.NodeExecMaps["n1"] = &context2.NodeExecution{Outputs: map[string]any{"f": string(fileJson)}}
	req, _ = http.NewRequest("POST", "http://x", nil)
	if err := m.buildBody(req); err != nil {
		t.Fatalf("buildBody binary error: %v", err)
	}
	if req.Header.Get("Content-Type") != "application/octet-stream" {
		t.Fatalf("unexpected ct %q", req.Header.Get("Content-Type"))
	}
	bb, _ := ioutil.ReadAll(req.Body)
	if string(bb) != "BINARY" {
		t.Fatalf("unexpected binary body %q", string(bb))
	}
}
