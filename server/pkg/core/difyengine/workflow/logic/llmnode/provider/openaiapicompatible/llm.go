package openaiapicompatible

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels/nodes"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/utils"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
	models2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/logic/llmnode/provider/openaiapicompatible/models"
	"github.com/sohu-mptc/dpilot/server/pkg/utils/encryptutils"
	"k8s.io/klog/v2"
)

type OpenaiApiCompatible struct {
	ctx       *context.WorkflowContext
	llmConfig *nodes.GraphLlmNodeData
}

func NewOpenaiApiCompatible(ctx *context.WorkflowContext, llmConfig *nodes.GraphLlmNodeData) *OpenaiApiCompatible {
	return &OpenaiApiCompatible{
		ctx:       ctx,
		llmConfig: llmConfig,
	}
}

func (m *OpenaiApiCompatible) DoRequest() (string, *models2.Usage, error) {
	param, err := m.getParam()
	if err != nil {
		return "", nil, err
	}
	encryptedConfig, err := m.getEncryptedConfig()
	if err != nil {
		return "", nil, err
	}
	url, err := m.getUrl(encryptedConfig)
	if err != nil {
		return "", nil, err
	}
	completions, err := m.doRequest(url, param, encryptedConfig.ApiKey)
	if err != nil {
		return "", nil, err
	}
	return m.getResult(completions)

}

func (m *OpenaiApiCompatible) getParam() (string, error) {
	dataMap := make(map[string]any)
	dataMap["model"] = m.llmConfig.Model.Name
	dataMap["stream"] = true
	for paramKey, paramVal := range m.llmConfig.Model.CompletionParams {
		dataMap[paramKey] = paramVal
	}

	// messages
	msgList := make([]map[string]any, 0)
	for _, item := range m.llmConfig.PromptTemplate {
		rawText, err := utils.AssignValue(m.ctx, item.Text)
		if err != nil {
			return "", err
		}
		msgList = append(msgList, map[string]any{
			"role":    item.Role,
			"content": rawText,
		})
	}

	if m.llmConfig.Vision != nil && m.llmConfig.Vision.Enabled &&
		m.llmConfig.Vision.Configs != nil && m.llmConfig.Vision.Configs.VariableSelector != nil {
		pics, err := m.ctx.GetNodeOutputValue(m.llmConfig.Vision.Configs.VariableSelector)
		if err != nil {
			klog.ErrorS(err, "GetNodeOutputValueFailed", "appId", m.ctx.Workflow.AppId, "taskId", m.ctx.TaskId, "selector", m.llmConfig.Vision.Configs.VariableSelector)
			return "", err
		}
		picUrls := make([]string, 0)
		err = json.Unmarshal([]byte(pics.(string)), &picUrls)
		if err != nil {
			klog.ErrorS(err, "UnmarshalFailed", "appId", m.ctx.Workflow.AppId, "taskId", m.ctx.TaskId, "pics", pics)
			return "", err
		}
		content := make([]any, 0)
		for _, picUrl := range picUrls {
			content = append(content, map[string]any{
				"type": "image_url",
				"image_url": map[string]string{
					"url": picUrl,
				},
			})
		}
		msgList = append(msgList, map[string]any{
			"role":    "user",
			"content": content,
		})
	}

	if msgList[len(msgList)-1]["role"] == "assistant" {
		msgList = msgList[:len(msgList)-1]
	}
	dataMap["messages"] = msgList
	dataBytes, err := json.Marshal(dataMap)
	if err != nil {
		return "", err
	}
	var out bytes.Buffer
	_ = json.Indent(&out, dataBytes, "", "    ")
	return out.String(), nil
}

func (m *OpenaiApiCompatible) getEncryptedConfig() (*models2.EncryptedConfig, error) {
	providerModels := m.ctx.ProviderModels
	var providerModel *difymodels.ProviderModel
	for _, model := range providerModels {
		if model.ModelName == m.llmConfig.Model.Name {
			providerModel = model
		}
	}
	if providerModel == nil {
		err := fmt.Errorf("provider model not found: %s", m.llmConfig.Model.Name)
		klog.ErrorS(err, "ProviderModelNotFound", "appId", m.ctx.Workflow.AppId, "runId", m.ctx.RunId, "taskId", m.ctx.TaskId)
		return nil, err
	}

	apiKey, err := encryptutils.Decrypt(providerModel.EncryptedConfig["api_key"], m.ctx.PrivateKeyPath, providerModel.TenantId)
	if err != nil {
		return nil, err
	}
	encryptedConfig := &models2.EncryptedConfig{
		Mode:     providerModel.EncryptedConfig["mode"],
		Endpoint: providerModel.EncryptedConfig["endpoint_url"],
		ApiKey:   apiKey,
	}
	return encryptedConfig, nil
}

func (m *OpenaiApiCompatible) getUrl(encryptedConfig *models2.EncryptedConfig) (string, error) {
	url := encryptedConfig.Endpoint
	if encryptedConfig.Mode == "chat" {
		if strings.HasSuffix(encryptedConfig.Endpoint, "/") {
			encryptedConfig.Endpoint = strings.TrimSuffix(encryptedConfig.Endpoint, "/")
		}
		url = fmt.Sprintf("%s/chat/completions", encryptedConfig.Endpoint)
	} else if encryptedConfig.Mode == "completion" {
		if strings.HasSuffix(encryptedConfig.Endpoint, "/") {
			encryptedConfig.Endpoint = strings.TrimSuffix(encryptedConfig.Endpoint, "/")
		}
		url = fmt.Sprintf("%s/completions", encryptedConfig.Endpoint)
	} else {
		err := fmt.Errorf("unsupported mode: %s", encryptedConfig.Mode)
		klog.ErrorS(err, "UnsupportedMode", "appId", m.ctx.Workflow.AppId, "runId", m.ctx.RunId, "taskId", m.ctx.TaskId)
		return "", err
	}
	return url, nil
}

func (m *OpenaiApiCompatible) getRequestId() string {
	return fmt.Sprintf("%s_%s", m.ctx.Workflow.AppId, m.ctx.RunId)
}

func (m *OpenaiApiCompatible) doRequest(url, param, apiKey string) ([]*models2.ChatCompletion, error) {
	req, err := http.NewRequest(http.MethodPost, url, strings.NewReader(param))
	if err != nil {
		klog.ErrorS(err, "BuildRequestFailed", "appId", m.ctx.Workflow.AppId, "runId", m.ctx.RunId, "taskId", m.ctx.TaskId)
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", apiKey))
	req.Header.Set("requestId", m.getRequestId())

	client := &http.Client{
		Timeout: 300 * time.Second,
	}

	resp, err := client.Do(req)

	if err != nil {
		klog.ErrorS(err, "DoRequestFailed", "appId", m.ctx.Workflow.AppId, "runId", m.ctx.RunId, "taskId", m.ctx.TaskId)
		return nil, err
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			klog.ErrorS(err, "CloseResponseBodyFailed", "AppId", m.ctx.Workflow.AppId, "RunId", m.ctx.RunId, "TaskId", m.ctx.TaskId)
		}
	}(resp.Body)

	if resp.StatusCode != http.StatusOK {
		e := fmt.Errorf("request mom failed, requestId:%s, statusCode:%d", m.getRequestId(), resp.StatusCode)
		klog.ErrorS(e, "DoRequestFailed", "StatusCode", resp.StatusCode, "AppId", m.ctx.Workflow.AppId, "RunId", m.ctx.RunId, "TaskId", m.ctx.TaskId)
		return nil, e
	}

	completions := make([]*models2.ChatCompletion, 0)
	reader := bufio.NewReader(resp.Body)
	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
		rawLine := string(line)
		rawLine = strings.TrimPrefix(rawLine, "data:")

		cc := models2.ChatCompletion{}
		if err = json.Unmarshal([]byte(rawLine), &cc); err == nil {
			completions = append(completions, &cc)
		}
	}
	return completions, nil
}

func (m *OpenaiApiCompatible) getResult(completions []*models2.ChatCompletion) (string, *models2.Usage, error) {
	var tokenUsage *models2.Usage
	var finished = false
	cutOffReason := ""
	buf := strings.Builder{}
	for _, result := range completions {
		if result.Usage != nil {
			tokenUsage = result.Usage
		}
		if result.Error != nil {
			klog.InfoS("Llm response error", "AppId", m.ctx.Workflow.AppId, "RunId", m.ctx.RunId, "TaskId", m.ctx.TaskId, "Error", result.Error.Error)
			errInfo := models2.ErrorDetail{}
			err := json.Unmarshal([]byte(result.Error.Error), &errInfo)
			if err != nil {
				return result.Error.Error, tokenUsage, nil
			}

			errParam := errInfo.Error.Param
			errCode := errInfo.Error.Code
			return errParam + ":" + errCode, tokenUsage, nil
		}
		if len(result.Choices) == 0 {
			continue
		}
		for _, choice := range result.Choices {
			buf.WriteString(choice.Delta.Content)
			if choice.FinishReason == "stop" {
				finished = true
				break
			}
			if choice.FinishReason != "" { // 输出存在违禁词，拦截
				cutOffReason = choice.FinishReason
				break
			}
		}
	}
	if finished {
		result := buf.String()
		result = strings.TrimPrefix(result, "```json")
		result = strings.TrimSuffix(result, "```")
		return result, tokenUsage, nil
	}
	if cutOffReason != "" {
		klog.InfoS("Llm response cut off", "AppId", m.ctx.Workflow.AppId, "RunId", m.ctx.RunId, "TaskId", m.ctx.TaskId)
		errMsg := fmt.Sprintf("{\"error\": \"%s\"}", cutOffReason)
		return errMsg, tokenUsage, nil
	}
	err := fmt.Errorf("llm response not finished")
	klog.ErrorS(nil, "Llm response not finished", "AppId", m.ctx.Workflow.AppId, "RunId", m.ctx.RunId, "TaskId", m.ctx.TaskId, "list", completions)
	return "", nil, err
}