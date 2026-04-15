package dify_builtin_agent

import (
	"context"
	"errors"
	"fmt"
	"time"

	difysdk2 "github.com/sohu-mptc/dpilot/server/pkg/platform/dify/difysdk"
	types2 "github.com/sohu-mptc/dpilot/server/pkg/platform/dify/types"
)

const (
	DifyUser = "dify_scheduler"
)

type DifyBuiltinWorkflowRunner struct {
	taskRunContext *types2.DifyBuiltinTaskRunContext
	postRunner     DifyBuiltinWorkflowPostRun
}

func NewDifyBuiltinWorkflowRunner(
	taskRunContext *types2.DifyBuiltinTaskRunContext,
	postRunner DifyBuiltinWorkflowPostRun) *DifyBuiltinWorkflowRunner {
	return &DifyBuiltinWorkflowRunner{
		taskRunContext: taskRunContext,
		postRunner:     postRunner,
	}
}

func (m *DifyBuiltinWorkflowRunner) Run() {
	m.RunDify()
}

func (m *DifyBuiltinWorkflowRunner) RunDify() {
	const maxRetries = 3
	var nodeResults []*difysdk2.WorkflowNodeResult
	var err error
	var lastErr error

	for i := 0; i < maxRetries; i++ {
		nodeResults, err = m.runWorkflow()
		if e := m.checkWorkflowResults(nodeResults, err); e == nil {
			// Success, break the retry loop
			m.notifySuccess(nodeResults[len(nodeResults)-1])
			return
		} else {
			lastErr = e
		}

		// If not the last attempt, wait before retrying
		if i < maxRetries-1 {
			time.Sleep(1 * time.Second)
		}
	}

	// All retries failed
	if m.postRunner != nil {
		m.notifyFailure(lastErr)
	}
}

func (m *DifyBuiltinWorkflowRunner) runWorkflow() ([]*difysdk2.WorkflowNodeResult, error) {
	var (
		ctx = context.Background()
		c   = difysdk2.NewClient(m.taskRunContext.PlatformURL, m.taskRunContext.ApiKey)
		req = &difysdk2.WorkflowRequest{
			Inputs: m.taskRunContext.Inputs,
			User:   DifyUser,
		}
		ch  chan difysdk2.WorkflowNodeResult
		err error
	)

	if ch, err = c.Api().WorkflowStream(ctx, req); err != nil {
		return nil, err
	}

	nodeResults := make([]*difysdk2.WorkflowNodeResult, 0)
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case nodeResult, isOpen := <-ch:
			if msg := nodeResult.Message; len(msg) > 0 {
				if msg == "done" {
					return nodeResults, nil
				} else {
					return nodeResults, fmt.Errorf("workflow stream error: %s", msg)
				}
			}
			if !isOpen {
				return nodeResults, errors.New("workflow stream closed")
			}
			nodeResults = append(nodeResults, &nodeResult)
		}
	}
}

func (m *DifyBuiltinWorkflowRunner) checkWorkflowResults(nodeResults []*difysdk2.WorkflowNodeResult, err error) error {
	if err != nil {
		return err
	}
	if nodeResults == nil || len(nodeResults) == 0 {
		return errors.New("workflow result is empty")
	}
	partialSucceeded := false
	err = nil
	for _, nodeResult := range nodeResults {
		if nodeResult.Event == types2.DifyNodeEventNodeFinished &&
			nodeResult.Data.Status != types2.DifyNodeStatusSucceeded &&
			nodeResult.Data.Status != types2.DifyNodeStatusPartialSucceeded {
			if len(nodeResult.Data.Error) == 0 {
				err = fmt.Errorf("node failed, node_type:%s title:'%s' error:'%s'",
					nodeResult.Data.NodeType, nodeResult.Data.Title, nodeResult.Data.Error)
			} else {
				err = errors.New(nodeResult.Data.Error)
			}
		}
		if nodeResult.Data.Status == types2.DifyNodeStatusPartialSucceeded {
			partialSucceeded = true
		}
	}
	if err != nil && !partialSucceeded {
		return err
	}
	lastEvent := nodeResults[len(nodeResults)-1]
	if lastEvent.Event != types2.DifyNodeEventWorkflowFinished {
		return fmt.Errorf("workflow_finished event not existed")
	}
	if lastEvent.Data.Status != types2.DifyNodeStatusSucceeded && lastEvent.Data.Status != types2.DifyNodeStatusPartialSucceeded {
		if len(lastEvent.Data.Error) == 0 {
			return fmt.Errorf("workflow failed, status:%s error:'%s'",
				lastEvent.Data.Status, lastEvent.Data.Error)
		} else {
			return errors.New(lastEvent.Data.Error)
		}
	}
	if _, ok := getFirstBusinessOutput(lastEvent.Data.Outputs); !ok {
		return errors.New("workflow business output is empty")
	}
	return nil
}

func (m *DifyBuiltinWorkflowRunner) notifyFailure(err error) {
	m.postRunner.WorkflowPostRun(m.taskRunContext.JobId, m.taskRunContext.TaskId, nil, err)
}

func (m *DifyBuiltinWorkflowRunner) notifySuccess(nodeResult *difysdk2.WorkflowNodeResult) {
	if m.postRunner == nil {
		return
	}
	if nodeResult == nil ||
		nodeResult.Event != types2.DifyNodeEventWorkflowFinished ||
		nodeResult.Data == nil ||
		(nodeResult.Data.Status != types2.DifyNodeStatusSucceeded && nodeResult.Data.Status != types2.DifyNodeStatusPartialSucceeded) {
		m.postRunner.WorkflowPostRun(
			m.taskRunContext.JobId,
			m.taskRunContext.TaskId,
			nil,
			errors.New("workflow result is empty"))
		return
	}
	if _, ok := getFirstBusinessOutput(nodeResult.Data.Outputs); !ok {
		m.postRunner.WorkflowPostRun(
			m.taskRunContext.JobId,
			m.taskRunContext.TaskId,
			nil,
			errors.New("workflow business output is empty"))
		return
	}
	m.postRunner.WorkflowPostRun(
		m.taskRunContext.JobId,
		m.taskRunContext.TaskId,
		nodeResult.Data.Outputs,
		nil)
}

func getFirstBusinessOutput(outputs map[string]interface{}) (interface{}, bool) {
	if len(outputs) == 0 {
		return nil, false
	}
	for k, v := range outputs {
		if k == "app_id" || k == "workflow_run_id" {
			continue
		}
		if v == nil {
			continue
		}
		return v, true
	}
	return nil, false
}
