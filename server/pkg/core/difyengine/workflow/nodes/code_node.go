package nodes

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels"
	context2 "github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
	"github.com/sohu-mptc/dpilot/server/pkg/utils/fileutils"
	"k8s.io/klog/v2"
)

type CodeNode struct {
	BaseNodeImpl
	baseDir       string
	maxRetryTimes int
}

func NewCodeNode(ctx *context2.WorkflowContext, graphNode *difymodels.GraphNode) *CodeNode {
	node := &CodeNode{
		BaseNodeImpl: BaseNodeImpl{
			nodeType:  constant.Code,
			ctx:       ctx,
			graphNode: graphNode,
		},
		baseDir:       "/tmp/dify",
		maxRetryTimes: 3,
	}
	node.NodeRunner = node
	return node
}

func (m *CodeNode) RunNode(nodeExec *context2.NodeExecution) error {
	params := make(map[string]any)
	for _, varItem := range m.graphNode.Data.CodeData.Variables {
		varName := varItem.Variable
		varValue, err := m.ctx.GetNodeOutputValueByAny(varItem.ValueSelector)
		if err != nil {
			return err
		}
		params[varName] = varValue
	}
	_ = m.ensureWorkDir()
	workDir := m.getWorkDir()

	// Validate workDir to prevent path traversal
	if !m.isValidWorkDir(workDir) {
		err := fmt.Errorf("invalid work directory: %s", workDir)
		klog.ErrorS(err, "Invalid work directory", "node_id", m.graphNode.Id)
		return err
	}

	_ = m.prepareScriptFile(workDir, params)

	// Use safe command execution with separate arguments
	pythonPath := getPythonExecPath()
	scriptPath := path.Join(workDir, "run.py")

	// Validate script path
	if !fileutils.CheckFileExists(scriptPath) {
		err := fmt.Errorf("script file does not exist: %s", scriptPath)
		klog.ErrorS(err, "Script file not found", "node_id", m.graphNode.Id)
		return err
	}

	result, err := m.runPythonScript(pythonPath, scriptPath)
	if err != nil {
		if m.graphNode.Data.CodeData.ErrorStrategy == "default-value" {
			defaultValues := m.graphNode.Data.CodeData.DefaultValue
			if len(defaultValues) > 0 {
				defaultValue := defaultValues[0]
				valueType := defaultValue.Type
				resultMap := make(map[string]any)
				switch valueType {
				case "string":
					resultMap[defaultValue.Key] = defaultValue.Value
				case "number":
					intVal, convErr := strconv.Atoi(defaultValue.Value)
					if convErr != nil {
						klog.ErrorS(convErr, "Unable to convert default value to number")
						return convErr
					}
					resultMap[defaultValue.Key] = intVal
				case "object":
					var objValue map[string]interface{}
					convErr := json.Unmarshal([]byte(defaultValue.Value), &objValue)
					if convErr != nil {
						klog.ErrorS(convErr, "Unable to convert default value to object")
						return convErr
					}
					resultMap[defaultValue.Key] = objValue
				case "array[string]":
					var arrValue []string
					convErr := json.Unmarshal([]byte(defaultValue.Value), &arrValue)
					if convErr != nil {
						klog.ErrorS(convErr, "Unable to convert default value to array[string]")
						return convErr
					}
					resultMap[defaultValue.Key] = arrValue
				case "array[number]":
					var arrValue []int
					convErr := json.Unmarshal([]byte(defaultValue.Value), &arrValue)
					if convErr != nil {
						klog.ErrorS(convErr, "Unable to convert default value to array[number]")
						return convErr
					}
					resultMap[defaultValue.Key] = arrValue
				case "array[object]":
					var arrValue []map[string]interface{}
					convErr := json.Unmarshal([]byte(defaultValue.Value), &arrValue)
					if convErr != nil {
						klog.ErrorS(convErr, "Unable to convert default value to array[object]")
						return convErr
					}
					resultMap[defaultValue.Key] = arrValue
				}
				nodeExec.Outputs = resultMap
				return nil
			}
		}
		klog.ErrorS(err, "Run code node failed", "node_name", m.graphNode.Data.Title, "result", result, "path", workDir)
		return err
	}
	var filteredResults []string
	// The logs in the code will also be returned through the results
	// So it is necessary to split them according to the newline character
	// The last result is the code result.
	// Empty strings ("") need to be removed from the results.
	for _, r := range strings.Split(result, "\n") {
		if r != "" {
			filteredResults = append(filteredResults, r)
		}
	}
	if len(filteredResults) == 0 {
		return fmt.Errorf("no output from python script")
	}
	result = normalizeJsonString(filteredResults[len(filteredResults)-1])
	resultMap := make(map[string]any)
	if err = json.Unmarshal([]byte(result), &resultMap); err != nil {
		return err
	}
	nodeExec.Outputs = resultMap
	return nil
}

// runPythonScript safely executes a Python script
func (m *CodeNode) runPythonScript(pythonPath, scriptPath string) (string, error) {
	buf := bytes.NewBuffer([]byte{})
	cmd := exec.Command(pythonPath, scriptPath)
	cmd.Stdout = buf
	cmd.Stderr = buf
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	if err := cmd.Start(); err != nil {
		klog.Errorf("StartCommandFailed Cmd:%s %s Error:%+v", pythonPath, scriptPath, err)
		return "", err
	}

	timer := time.AfterFunc(5000*time.Millisecond, func() {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		klog.Warningf("KillProcess:runPythonScript Command:%s %s Timeout:5000(ms)", pythonPath, scriptPath)
	})

	err := cmd.Wait()
	timer.Stop()
	return buf.String(), err
}

// isValidWorkDir validates the work directory path
func (m *CodeNode) isValidWorkDir(workDir string) bool {
	// Check if path is within baseDir
	if !strings.HasPrefix(workDir, m.baseDir) {
		return false
	}
	// Check for path traversal attempts
	if strings.Contains(workDir, "..") {
		return false
	}
	return true
}

func (m *CodeNode) getWorkDir() string {
	// Sanitize RunId to prevent path traversal
	sanitizedRunId := sanitizePathComponent(m.ctx.RunId)
	return path.Join(m.baseDir, sanitizedRunId)
}

// sanitizePathComponent removes dangerous characters from path components
func sanitizePathComponent(component string) string {
	// Remove any path separators and parent directory references
	component = strings.ReplaceAll(component, "/", "_")
	component = strings.ReplaceAll(component, "\\", "_")
	component = strings.ReplaceAll(component, "..", "_")
	component = strings.ReplaceAll(component, "~", "_")

	// Only allow alphanumeric, dash, underscore
	var result strings.Builder
	for _, c := range component {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
			(c >= '0' && c <= '9') || c == '-' || c == '_' {
			result.WriteRune(c)
		}
	}

	sanitized := result.String()
	if sanitized == "" {
		sanitized = "default"
	}
	return sanitized
}

func (m *CodeNode) ensureWorkDir() error {
	workDir := m.getWorkDir()
	if fileutils.CheckDirExists(workDir) {
		if err := os.RemoveAll(workDir); err != nil {
			return err
		}
	}
	return os.MkdirAll(workDir, os.ModeDir|os.ModePerm)
}

func (m *CodeNode) generateScriptContent(params map[string]any) string {
	var builder strings.Builder
	builder.WriteString("import json\n\n")
	builder.WriteString(m.graphNode.Data.CodeData.Code)
	builder.WriteString("\n")
	builder.WriteString("if __name__ == '__main__':\n")
	builder.WriteString(fmt.Sprintf("    result=main(%s)\n", mapToParamString(params)))
	builder.WriteString("    json_result = json.dumps(result, ensure_ascii=False)\n")
	builder.WriteString("    print(json_result)\n")
	return builder.String()
}

func (m *CodeNode) prepareScriptFile(workDir string, params map[string]any) error {
	if err := m.ensureWorkDir(); err != nil {
		return err
	}

	// Validate workDir is safe
	if !fileutils.IsPathWithinBase(m.baseDir, workDir) {
		return fmt.Errorf("work directory is outside base directory")
	}

	scriptContent := m.generateScriptContent(params)
	runFilePath := path.Join(workDir, "run.py")

	// Additional validation for the script file path
	if !fileutils.IsPathWithinBase(workDir, runFilePath) {
		return fmt.Errorf("script file path is invalid")
	}
	_ = fileutils.WriteFile(runFilePath, scriptContent)
	return nil
}

func mapToParamString(params map[string]any) string {
	var builder strings.Builder
	var items []string

	for key, value := range params {
		i := fmt.Sprintf("%s=%s", key, convertParamString(value))
		items = append(items, i)
	}
	builder.WriteString(strings.Join(items, ", "))
	return builder.String()
}

func convertParamString(value interface{}) string {
	if value == nil {
		return "None"
	}
	var formattedValue string
	switch v := value.(type) {
	case string:
		formattedValue = fmt.Sprintf("%s", strconv.Quote(v))
	case bool:
		if v {
			formattedValue = "True"
		} else {
			formattedValue = "False"
		}
	case []interface{}:
		valueBytes, _ := json.Marshal(v)
		valueJson := strings.Replace(string(valueBytes), ":null", ":None", -1)
		valueJson = strings.Replace(valueJson, "true", "True", -1)
		valueJson = strings.Replace(valueJson, "false", "False", -1)
		formattedValue = fmt.Sprintf("%s", valueJson)
	case map[string]interface{}:
		valueJson := make([]string, 0)
		for subKey, subValue := range v {
			valueJson = append(valueJson, fmt.Sprintf("%s:%s", strconv.Quote(subKey), convertParamString(subValue)))
		}
		formattedValue = fmt.Sprintf("{%s}", strings.Join(valueJson, ","))
	default:
		formattedValue = fmt.Sprintf("%v", v)
	}
	return formattedValue
}

func normalizeJsonString(jsonStr string) string {
	//re := regexp.MustCompile(`'([\w]+)'`)
	//return re.ReplaceAllStringFunc(jsonStr, func(m string) string {
	//	return `"` + m[1:len(m)-1] + `"`
	//})
	return jsonStr
}

func getPythonExecPath() string {
	const linuxPath = "/usr/local/python3.10/bin/python3.10"
	const macPath = "/Users/lennydou/.pyenv/shims/python"
	if fileutils.CheckFileExists(macPath) {
		return macPath
	}
	if fileutils.CheckFileExists(linuxPath) {
		return linuxPath
	}
	return "python"
}
