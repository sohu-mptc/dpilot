package httpnode

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/sohu-mptc/dpilot/server/cmd/dpilot/app/configuration"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels/nodes"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/utils"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/logic/httpnode/method_type"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/logic/httpnode/requestmodle"
	"github.com/sohu-mptc/dpilot/server/pkg/utils/httputils"
	"k8s.io/klog/v2"
)

// HttpRequestRunnerInterface defines the minimal interface used by callers.
// It allows tests to inject a fake runner.
type HttpRequestRunnerInterface interface {
	DoRequest() (*requestmodle.ResponseData, error)
}

// NewHttpRequestRunnerFn is a factory that constructs a runner. Production code
// defaults to NewHttpRequestRunner. Tests may override this to provide fakes.
var NewHttpRequestRunnerFn = func(requestParams *nodes.GraphHttpRequestNodeData, ctx *context.WorkflowContext) HttpRequestRunnerInterface {
	return NewHttpRequestRunner(requestParams, ctx)
}

type HttpRequestRunner struct {
	requestParams *nodes.GraphHttpRequestNodeData
	ctx           *context.WorkflowContext
}

func NewHttpRequestRunner(requestParams *nodes.GraphHttpRequestNodeData, ctx *context.WorkflowContext) *HttpRequestRunner {
	return &HttpRequestRunner{
		requestParams: requestParams,
		ctx:           ctx,
	}
}

func (m *HttpRequestRunner) DoRequest() (*requestmodle.ResponseData, error) {
	newUrl := m.buildUrl(m.requestParams.Url)
	if newUrl == "" {
		err := errors.New("BuildUrl error")
		klog.ErrorS(err, "url", m.requestParams.Url)
		return nil, err
	}

	// Validate URL for SSRF protection
	if err := httputils.ValidateURL(newUrl); err != nil {
		klog.ErrorS(err, "URL validation failed", "url", newUrl)
		return nil, fmt.Errorf("URL validation failed: %w", err)
	}

	var reader io.Reader
	req, err := http.NewRequest(method_type.ConvertToMethodType(m.requestParams.Method), newUrl, reader)
	if err != nil {
		klog.ErrorS(err, "BuildRequestFailed")
		data := requestmodle.EmptyResponseData()
		return data, err
	}
	authErr := m.buildAuth(req)
	if authErr != nil {
		return requestmodle.EmptyResponseData(), authErr
	}

	paramErr := m.buildParams(req)
	if paramErr != nil {
		return requestmodle.EmptyResponseData(), paramErr
	}

	headerErr := m.buildHeaders(req)
	if headerErr != nil {
		return requestmodle.EmptyResponseData(), headerErr
	}

	bodyErr := m.buildBody(req)
	if bodyErr != nil {
		return requestmodle.EmptyResponseData(), bodyErr
	}

	client := &http.Client{
		Timeout: time.Duration(m.getTimeout()) * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		klog.ErrorS(err, "DoRequestFailed")
		return requestmodle.EmptyResponseData(), err
	}
	defer resp.Body.Close()

	// Read the response body
	respReader := bufio.NewReader(resp.Body)
	buf := new(bytes.Buffer)
	_, err = respReader.WriteTo(buf)
	if err != nil {
		klog.ErrorS(err, "ReadResponseBodyFailed")
		return requestmodle.EmptyResponseData(), err
	}
	headers := resp.Header
	headerMap := make(map[string]string)
	for k, v := range headers {
		headerMap[k] = v[0]
	}
	return requestmodle.NewResponseData(resp.StatusCode, headerMap, buf.String(), nil), nil
}

func (m *HttpRequestRunner) buildUrl(rowUrl string) string {
	if !strings.Contains(rowUrl, "{{#") || !strings.Contains(rowUrl, "#}}") {
		return rowUrl
	}
	re := regexp.MustCompile(`{{#(.*?)#}}`)
	newUrl := re.ReplaceAllStringFunc(rowUrl,
		func(match string) string {
			value, err := utils.AssignValue(m.ctx, match)
			if err != nil {
				return match
			}
			return value
		})
	if strings.Contains(newUrl, "{{#") || strings.Contains(newUrl, "#}}") {
		return ""
	}
	return newUrl
}

func (m *HttpRequestRunner) buildAuth(req *http.Request) error {
	auth := m.requestParams.Authorization
	if auth.Type == "api-key" {
		if auth.Config == nil {
			klog.ErrorS(errors.New("AuthorizationApiKeyConfigIsNil"), "AuthorizationConfigIsNil, auth: %s", auth)
			return errors.New("AuthorizationConfigIsNil")
		}

		if auth.Config.ApiKey == "" {
			klog.ErrorS(errors.New("AuthorizationApiKeyIsEmpty"), "AuthorizationApiKeyIsEmpty, auth: %s", auth)
			return errors.New("AuthorizationApiKeyIsEmpty")
		}

		apiKey := auth.Config.ApiKey
		if strings.HasPrefix(apiKey, "{{#") {
			value, err := utils.AssignValue(m.ctx, apiKey)
			if err != nil {
				klog.ErrorS(err, "AssignValueFailed", "apiKey", apiKey)
				return err
			}
			apiKey = value
		}
		switch auth.Config.Type {
		case "basic":
			req.Header.Set("Authorization", "Basic "+apiKey)
		case "bearer":
			req.Header.Set("Authorization", "Bearer "+apiKey)
		case "custom":
			req.Header.Set(auth.Config.Header, apiKey)
		default:
		}
	}
	return nil
}

func (m *HttpRequestRunner) buildParams(req *http.Request) error {
	if m.requestParams.Params == "" {
		return nil
	}
	params := strings.Split(m.requestParams.Params, "\n")
	if len(params) > 0 {
		values := url.Values{}
		for _, param := range params {
			paramKV := strings.Split(param, ":")
			if len(paramKV) < 2 {
				klog.ErrorS(errors.New("InvalidParam"), "InvalidParam, param: %s", param)
				return errors.New("InvalidParam")
			}
			pKey, pValue := paramKV[0], paramKV[1]
			if strings.HasPrefix(pKey, "{{#") {
				value, err := utils.AssignValue(m.ctx, pKey)
				if err != nil {
					klog.ErrorS(err, "AssignValueFailed", "key", pKey)
					return err
				}
				pKey = value
			}
			if strings.HasPrefix(pValue, "{{#") {
				value, err := utils.AssignValue(m.ctx, pValue)
				if err != nil {
					klog.ErrorS(err, "AssignValueFailed", "value", pValue)
					return err
				}
				pValue = value
			}
			values.Set(pKey, pValue)
		}
		req.URL.RawQuery = values.Encode()
	}
	return nil
}

func (m *HttpRequestRunner) buildHeaders(req *http.Request) error {
	if m.requestParams.Headers == "" {
		return nil
	}
	headers := strings.Split(m.requestParams.Headers, "\n")
	if len(headers) > 0 {
		for _, header := range headers {
			headerKV := strings.Split(header, ":")
			if len(headerKV) != 2 {
				klog.ErrorS(errors.New("InvalidHeader"), "InvalidHeader, header: %s", header)
				return errors.New("InvalidHeader")
			}
			if strings.HasPrefix(headerKV[0], "{{#") {
				value, err := utils.AssignValue(m.ctx, headerKV[0])
				if err != nil {
					klog.ErrorS(err, "AssignValueFailed", "key", headerKV[0])
					return err
				}
				headerKV[0] = value
			}
			if strings.HasPrefix(headerKV[1], "{{#") {
				value, err := utils.AssignValue(m.ctx, headerKV[1])
				if err != nil {
					klog.ErrorS(err, "AssignValueFailed", "value", headerKV[1])
					return err
				}
				headerKV[1] = value
			}
			req.Header.Add(headerKV[0], headerKV[1])
		}
	}
	return nil
}

func (m *HttpRequestRunner) buildBody(req *http.Request) error {
	switch m.requestParams.Body.Type {
	case "form-data":
		// Create a buffer
		var buffer bytes.Buffer
		// Create multipart writer
		writer := multipart.NewWriter(&buffer)
		for _, innerVal := range m.requestParams.Body.Data {
			if innerVal.Type == "file" {
				data := innerVal.File
				nodeId, paramKey := data[0], data[1]
				fileOutput, err := m.ctx.GetNodeOutputValue(data)
				if err != nil {
					klog.ErrorS(errors.New("BuildFormDataRequestFailed, file not exist"), "nodeId: %s, key: %s", nodeId, paramKey)
					return err
				}

				var file map[string]any
				if err := json.Unmarshal([]byte(fileOutput.(string)), &file); err == nil {
					if err := writeFile(writer, file, innerVal.Key); err != nil {
						klog.ErrorS(err, "AddFileDataFailed", "nodeId", nodeId, "key", paramKey, "url", file["url"])
						return err
					}
				}

				var files []map[string]any
				if err := json.Unmarshal([]byte(fileOutput.(string)), &files); err == nil {
					if len(files) > 0 {
						for _, file := range files {
							if err := writeFile(writer, file, innerVal.Key); err != nil {
								klog.ErrorS(err, "AddFileDataFailed", "nodeId", nodeId, "key", paramKey, "url", file["url"])
								return err
							}
						}
					}
				}
			} else {
				if strings.HasPrefix(innerVal.Value, "{{#") {
					value, err := utils.AssignValue(m.ctx, innerVal.Value)
					if err != nil {
						klog.ErrorS(err, "AssignValueFailed", "value", innerVal.Value)
						return err
					}
					innerVal.Value = value
				}
				if strings.HasPrefix(innerVal.Key, "{{#") {
					value, err := utils.AssignValue(m.ctx, innerVal.Key)
					if err != nil {
						klog.ErrorS(err, "AssignValueFailed", "key", innerVal.Key)
						return err
					}
					innerVal.Key = value
				}
				err := writer.WriteField(innerVal.Key, innerVal.Value)
				if err != nil {
					klog.ErrorS(err, "AddFieldDataFailed", "key", innerVal.Key, "value", innerVal.Value)
					return err
				}
			}
		}
		// Close writer
		if err := writer.Close(); err != nil {
			klog.ErrorS(err, "CloseWriterFailed")
			return err
		}
		req.Header.Set("Content-Type", writer.FormDataContentType())
		req.Body = io.NopCloser(&buffer)
		return nil
	case "x-www-form-urlencoded":
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		data := make([]string, 0)
		for _, innerVal := range m.requestParams.Body.Data {
			if innerVal.Key != "" && innerVal.Value != "" {
				if strings.HasPrefix(innerVal.Value, "{{#") {
					value, err := utils.AssignValue(m.ctx, innerVal.Value)
					if err != nil {
						klog.ErrorS(err, "AssignValueFailed", "value", innerVal.Value)
						return err
					}
					innerVal.Value = value
				}
				if strings.HasPrefix(innerVal.Key, "{{#") {
					value, err := utils.AssignValue(m.ctx, innerVal.Key)
					if err != nil {
						klog.ErrorS(err, "AssignValueFailed", "key", innerVal.Key)
						return err
					}
					innerVal.Key = value
				}
				data = append(data, innerVal.Key+"="+innerVal.Value)
			}
		}
		req.Body = io.NopCloser(strings.NewReader(strings.Join(data, "&")))
		return nil
	case "json":
		req.Header.Set("Content-Type", "application/json")

		datas := m.requestParams.Body.Data
		if len(datas) == 0 {
			klog.ErrorS(errors.New("JsonDataIsEmpty"), "JsonDataIsEmpty", "data", m.requestParams.Body.Data)
			return errors.New("JsonDataIsEmpty")
		}
		data := m.requestParams.Body.Data[0].Value // only one json data
		if strings.HasPrefix(data, "{") {
			value, err := utils.AssignValue(m.ctx, data)
			if err != nil {
				klog.ErrorS(err, "AssignValueFailed", "value", data)
				return err
			}
			req.Body = io.NopCloser(strings.NewReader(value))
		} else if strings.HasPrefix(data, "[") {
			// In the case where the JSON contains parameter formulas that need to be read
			// it is necessary to replace {{# with \"{{# in order to successfully deserialize it.
			data = strings.Replace(data, "{{#", "\"{{#", -1)
			data = strings.Replace(data, "#}}", "#}}\"", -1)
			params := make([]string, 0)
			err := json.Unmarshal([]byte(data), &params)
			if err != nil {
				klog.ErrorS(err, "UnmarshalJsonDataFailed", "data", data)
				return err
			}
			newParam := make([]any, 0)
			for _, v := range params {
				if strings.HasPrefix(v, "{{#") {
					value, err := utils.AssignValue(m.ctx, v)
					if err != nil {
						klog.ErrorS(err, "AssignValueFailed", "value", v)
						return err
					}
					newParam = append(newParam, value)
				}
			}
			marshal, err := json.Marshal(newParam)
			if err != nil {
				klog.ErrorS(err, "MarshalJsonDataFailed", "data", newParam)
				return err
			}
			req.Body = io.NopCloser(bytes.NewReader(marshal))
		}
		return nil
	case "raw-text":
		req.Header.Set("Content-Type", "text/plain")
		data := m.requestParams.Body.Data[0].Value // only one raw text data
		if strings.HasPrefix(data, "{{#") {
			value, err := utils.AssignValue(m.ctx, data)
			if err != nil {
				klog.ErrorS(err, "AssignValueFailed", "value", data)
				return err
			}
			data = value
		}
		req.Body = io.NopCloser(strings.NewReader(data))
		return nil
	case "binary":
		req.Header.Set("Content-Type", "application/octet-stream")
		data := m.requestParams.Body.Data[0].File
		nodeId, paramKey := data[0], data[1]
		fileOutput, err := m.ctx.GetNodeOutputValue(data)
		if err != nil {
			klog.ErrorS(errors.New("BuildBinaryRequestFailed, file not exist"), "nodeId: %s, key: %s", nodeId, paramKey)
			return err
		}
		var file map[string]any
		if err := json.Unmarshal([]byte(fileOutput.(string)), &file); err != nil {
			klog.ErrorS(errors.New("BuildBinaryRequestFailed, file not exist"), "nodeId: %s, key: %s", nodeId, paramKey)
			return err
		}
		if url, exist := file["url"]; exist {
			binaryData, err := downloadBinaryData(url.(string))
			if err != nil {
				klog.ErrorS(err, "DownloadBinaryDataFailed")
				return err
			}
			req.Body = io.NopCloser(bytes.NewReader(binaryData))
			return nil
		} else {
			klog.ErrorS(errors.New("BuildBinaryRequestFailed, url not exist"), "nodeId: %s, key: %s", nodeId, paramKey)
			return errors.New("BuildBinaryRequestFailed")
		}
	case "none":
		return nil
	default:
		return errors.New("InvalidBodyType")
	}
}

func (m *HttpRequestRunner) getTimeout() int {
	timeout := m.requestParams.Timeout
	if timeout != nil {
		if timeout.Connect > 0 {
			return timeout.Connect
		}
		if timeout.MaxConnectTimeout > 0 {
			return timeout.MaxConnectTimeout
		}
	}
	return configuration.DefaultMaxConnectTimeout
}

func writeFile(writer *multipart.Writer, file map[string]any, paramName string) error {
	if url, found := file["url"]; found {
		if binaryData, err := downloadBinaryData(url.(string)); err == nil {
			if part, err := writer.CreateFormFile(paramName, file["filename"].(string)); err == nil {
				if _, err = part.Write(binaryData); err == nil {
					return nil
				}
			}
		}
	}
	return errors.New("WriteFileFailed")
}

// downloadBinaryData downloads binary data from URL
func downloadBinaryData(fileURL string) ([]byte, error) {
	// Validate URL for SSRF protection
	if err := httputils.ValidateURL(fileURL); err != nil {
		return nil, fmt.Errorf("URL validation failed: %w", err)
	}

	client := &http.Client{
		Timeout: httputils.DefaultTimeout,
	}

	resp, err := client.Get(fileURL)
	if err != nil {
		return nil, fmt.Errorf("error downloading file: %v", err)
	}
	defer resp.Body.Close()

	// Ensure we got a successful response
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to retrieve file, status code: %d", resp.StatusCode)
	}

	// Limit read size to prevent memory exhaustion
	limitedReader := io.LimitReader(resp.Body, httputils.MaxDownloadSize)
	data, err := io.ReadAll(limitedReader)
	if err != nil {
		return nil, fmt.Errorf("error reading file data: %v", err)
	}

	// Check if size limit was reached
	if len(data) >= httputils.MaxDownloadSize {
		return nil, fmt.Errorf("file size exceeds maximum allowed size of %d bytes", httputils.MaxDownloadSize)
	}

	return data, nil
}