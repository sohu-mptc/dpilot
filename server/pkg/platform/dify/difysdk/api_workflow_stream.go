package difysdk

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/sohu-mptc/dpilot/server/pkg/platform/dify/types"
)

type WorkflowRequest struct {
	Inputs       map[string]interface{} `json:"inputs"`
	ResponseMode string                 `json:"response_mode"`
	User         string                 `json:"user"`
}

type WorkflowNodeResultData struct {
	Error       string  `json:"error"`
	ElapsedTime float64 `json:"elapsed_time"`
	CreatedAt   int64   `json:"created_at"`
	FinishedAt  int64   `json:"finished_at"`
	NodeId      string  `json:"node_id"`
	Title       string  `json:"title"`

	Status   types.DifyNodeStatus `json:"status"`
	NodeType types.DifyNodeType   `json:"node_type"`

	Inputs  map[string]interface{} `json:"inputs"`
	Outputs map[string]interface{} `json:"outputs"`
}

type WorkflowNodeResult struct {
	WorkflowRunId string `json:"workflow_run_id"`
	TaskID        string `json:"task_id"`

	Event   types.DifyNodeEvent     `json:"event"`
	Data    *WorkflowNodeResultData `json:"data"`
	Message string                  `json:"-"`
}

func (api *API) WorkflowStreamRaw(ctx context.Context, req *WorkflowRequest) (*http.Response, error) {
	req.ResponseMode = "streaming"

	httpReq, err := api.createBaseRequest(ctx, http.MethodPost, "/v1/workflows/run", req)
	if err != nil {
		return nil, err
	}
	return api.c.sendRequest(httpReq)
}

func (api *API) WorkflowStream(
	ctx context.Context,
	req *WorkflowRequest) (chan WorkflowNodeResult, error) {
	httpResp, err := api.WorkflowStreamRaw(ctx, req)
	if err != nil {
		return nil, err
	}

	streamChannel := make(chan WorkflowNodeResult)
	go api.workflowStreamHandle(ctx, httpResp, streamChannel)
	return streamChannel, nil
}

func (api *API) workflowStreamHandle(
	ctx context.Context,
	resp *http.Response,
	streamChannel chan WorkflowNodeResult) {
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			fmt.Println(err.Error())
		}
	}(resp.Body)
	defer close(streamChannel)

	isWorkflowFinished := false
	reader := bufio.NewReader(resp.Body)
	for {
		select {
		case <-ctx.Done():
			return
		default:
			line, err := reader.ReadBytes('\n')
			if err != nil {
				// SSE servers may close the connection immediately after the final
				// event, so we still need to process the trailing partial line.
				if len(bytes.TrimSpace(line)) > 0 {
					done, parseErr := handleWorkflowStreamLine(line, streamChannel, &isWorkflowFinished)
					if parseErr != nil {
						streamChannel <- WorkflowNodeResult{
							Message: fmt.Sprintf("error unmarshalling event: %v", parseErr),
						}
						return
					}
					if done {
						return
					}
				}

				if err == io.EOF {
					if isWorkflowFinished {
						streamChannel <- WorkflowNodeResult{
							Message: "done",
						}
					} else {
						streamChannel <- WorkflowNodeResult{
							Message: "error reading line: EOF",
						}
					}
					return
				}

				streamChannel <- WorkflowNodeResult{
					Message: fmt.Sprintf("error reading line: %v", err),
				}
				return
			}

			done, parseErr := handleWorkflowStreamLine(line, streamChannel, &isWorkflowFinished)
			if parseErr != nil {
				streamChannel <- WorkflowNodeResult{
					Message: fmt.Sprintf("error unmarshalling event: %v", parseErr),
				}
				return
			}
			if done {
				return
			}
		}
	}
}

func handleWorkflowStreamLine(
	line []byte,
	streamChannel chan WorkflowNodeResult,
	isWorkflowFinished *bool) (bool, error) {
	if !bytes.HasPrefix(line, []byte("data:")) {
		return false, nil
	}
	line = bytes.TrimPrefix(line, []byte("data:"))
	line = bytes.TrimSpace(line)
	if len(line) == 0 {
		return false, nil
	}

	var nodeResult WorkflowNodeResult
	if err := json.Unmarshal(line, &nodeResult); err != nil {
		return false, err
	}
	if !strings.HasSuffix(string(nodeResult.Event), "_finished") {
		return false, nil
	}
	if nodeResult.Event == "workflow_finished" {
		*isWorkflowFinished = true
	}
	streamChannel <- nodeResult
	return false, nil
}
