package handlers

import (
	"errors"
	"fmt"
	"io"
	"net"
	"regexp"
	"strings"
	"time"

	"github.com/sohu-mptc/dpilot/server/pkg/core/httpserver/response"
	"github.com/sohu-mptc/dpilot/server/pkg/core/models"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb/pgmodels"
	"gopkg.in/yaml.v3"
)

type platformConfigProvider interface {
	GetN8NConfig() (*pgmodels.N8NConfig, error)
	GetDifyConfig() (*pgmodels.DifyConfig, error)
}

// JobValidator Used to validate job validity
type JobValidator struct {
	jobContent string
	config     platformConfigProvider
}

var netDialTimeout = func(network, address string, timeout time.Duration) (net.Conn, error) {
	return net.DialTimeout(network, address, timeout)
}

// NewJobValidator Create a new JobValidator
func NewJobValidator(jobContent string) *JobValidator {
	return &JobValidator{
		jobContent: jobContent,
	}
}

func NewJobValidatorWithPlatformConfig(jobContent string, provider platformConfigProvider) *JobValidator {
	return &JobValidator{
		jobContent: jobContent,
		config:     provider,
	}
}

// ValidateJob Perform complete job validation
// Returns error list, nil if no errors
func (v *JobValidator) ValidateJob() []response.ValidationIssue {
	var issues []response.ValidationIssue

	// 1. Validate YAML format
	job, err := v.validateYAMLFormat()
	if err != nil {
		if err.Error() == "job content required" {
			return []response.ValidationIssue{{Code: "job.validation.job_content_required"}}
		}
		return []response.ValidationIssue{{
			Code:   "job.validation.yaml_invalid",
			Params: map[string]interface{}{"reason": err.Error()},
		}}
	}

	// 2. Validate basic fields
	if errs := v.validateBasicFields(job); len(errs) > 0 {
		issues = append(issues, errs...)
	}

	// 3. Validate datasource connections
	if errs := v.validateDataSourceConnections(job); len(errs) > 0 {
		issues = append(issues, errs...)
	}

	// 4. Validate Transform configuration
	if errs := v.validateTransforms(job); len(errs) > 0 {
		issues = append(issues, errs...)
	}

	// 5. Validate WorkflowFunctions
	if errs := v.validateWorkflowFunctions(job); len(errs) > 0 {
		issues = append(issues, errs...)
	}

	// 6. Validate WorkflowFunctions uniqueness
	if errs := v.validateWorkflowFunctionUniqueness(job); len(errs) > 0 {
		issues = append(issues, errs...)
	}

	// 7. Validate Projection syntax
	if errs := v.validateProjectionSyntax(job); len(errs) > 0 {
		issues = append(issues, errs...)
	}

	// 8. Validate functions in Projection
	if errs := v.validateProjectionFunctions(job); len(errs) > 0 {
		issues = append(issues, errs...)
	}

	// 9. Validate workflow-dependent platform configuration
	if errs := v.validateWorkflowPlatformURLs(job); len(errs) > 0 {
		issues = append(issues, errs...)
	}

	return issues
}

// validateYAMLFormat Validate YAML format
func (v *JobValidator) validateYAMLFormat() (*models.Job, error) {
	if strings.TrimSpace(v.jobContent) == "" {
		return nil, errors.New("job content required")
	}

	var job models.Job
	if err := yaml.Unmarshal([]byte(v.jobContent), &job); err != nil {
		return nil, err
	}

	return &job, nil
}

// validateBasicFields Validate basic fields
func (v *JobValidator) validateBasicFields(job *models.Job) []response.ValidationIssue {
	var issues []response.ValidationIssue

	// Validate source
	if job.Source == nil {
		issues = append(issues, response.ValidationIssue{Code: "job.validation.source_required"})
	} else {
		if issue := v.validateDataSource(job.Source, "source"); issue.Code != "" {
			issues = append(issues, issue)
		}
	}

	// Validate sink
	if job.Sink == nil {
		issues = append(issues, response.ValidationIssue{Code: "job.validation.sink_required"})
	} else {
		if issue := v.validateDataSource(job.Sink, "sink"); issue.Code != "" {
			issues = append(issues, issue)
		}
	}

	// Validate transforms
	if len(job.Transforms) == 0 {
		issues = append(issues, response.ValidationIssue{Code: "job.validation.transforms_required"})
	}

	return issues
}

// validateDataSource Validate single datasource configuration
func (v *JobValidator) validateDataSource(ds *models.DataSource, name string) response.ValidationIssue {
	if ds.Type == "" {
		return response.ValidationIssue{Code: "job.validation.datasource_type_required", Params: map[string]interface{}{"name": name}}
	}

	validTypes := map[string]bool{"mysql": true, "postgres": true, "doris": true}
	if !validTypes[strings.ToLower(ds.Type)] {
		return response.ValidationIssue{Code: "job.validation.datasource_type_invalid", Params: map[string]interface{}{"name": name, "value": ds.Type}}
	}

	if ds.Ip == "" {
		return response.ValidationIssue{Code: "job.validation.datasource_ip_required", Params: map[string]interface{}{"name": name}}
	}

	if !isValidHost(ds.Ip) {
		return response.ValidationIssue{Code: "job.validation.datasource_ip_invalid", Params: map[string]interface{}{"name": name, "value": ds.Ip}}
	}

	if ds.Port <= 0 || ds.Port > 65535 {
		return response.ValidationIssue{Code: "job.validation.datasource_port_invalid", Params: map[string]interface{}{"name": name, "value": ds.Port}}
	}

	if ds.Username == "" {
		return response.ValidationIssue{Code: "job.validation.datasource_username_required", Params: map[string]interface{}{"name": name}}
	}

	if strings.TrimSpace(ds.Password) == "" {
		return response.ValidationIssue{Code: "job.validation.datasource_password_required", Params: map[string]interface{}{"name": name}}
	}

	return response.ValidationIssue{}
}

// validateDataSourceConnections Validate datasource connections
func (v *JobValidator) validateDataSourceConnections(job *models.Job) []response.ValidationIssue {
	var issues []response.ValidationIssue

	// Validate source connection
	if job.Source != nil {
		if addr, err := v.testDataSourceConnection(job.Source); err != nil {
			issues = append(issues, response.ValidationIssue{
				Code:   "job.validation.datasource_unreachable",
				Params: map[string]interface{}{"name": "source", "addr": addr, "reason": err.Error()},
			})
		}
	}

	// Validate sink connection
	if job.Sink != nil {
		if addr, err := v.testDataSourceConnection(job.Sink); err != nil {
			issues = append(issues, response.ValidationIssue{
				Code:   "job.validation.datasource_unreachable",
				Params: map[string]interface{}{"name": "sink", "addr": addr, "reason": err.Error()},
			})
		}
	}

	return issues
}

// testDataSourceConnection Test datasource connection
func (v *JobValidator) testDataSourceConnection(ds *models.DataSource) (string, error) {
	// Test network connection
	addr := fmt.Sprintf("%s:%d", ds.Ip, ds.Port)
	conn, err := netDialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return addr, err
	}
	defer conn.Close()

	return addr, nil
}

type noopConn struct{}

func (noopConn) Read(_ []byte) (int, error)         { return 0, io.EOF }
func (noopConn) Write(b []byte) (int, error)        { return len(b), nil }
func (noopConn) Close() error                       { return nil }
func (noopConn) LocalAddr() net.Addr                { return &net.TCPAddr{} }
func (noopConn) RemoteAddr() net.Addr               { return &net.TCPAddr{} }
func (noopConn) SetDeadline(_ time.Time) error      { return nil }
func (noopConn) SetReadDeadline(_ time.Time) error  { return nil }
func (noopConn) SetWriteDeadline(_ time.Time) error { return nil }

// validateTransforms Validate Transform configuration
func (v *JobValidator) validateTransforms(job *models.Job) []response.ValidationIssue {
	var issues []response.ValidationIssue

	for idx, transform := range job.Transforms {
		if transform == nil {
			issues = append(issues, response.ValidationIssue{Code: "job.validation.transform_nil", Params: map[string]interface{}{"index": idx}})
			continue
		}

		// Validate source_table
		if strings.TrimSpace(transform.SourceTable) == "" {
			issues = append(issues, response.ValidationIssue{Code: "job.validation.transform_source_table_required", Params: map[string]interface{}{"index": idx}})
		} else if !isValidTableName(transform.SourceTable) {
			issues = append(issues, response.ValidationIssue{Code: "job.validation.transform_source_table_invalid", Params: map[string]interface{}{"index": idx, "value": transform.SourceTable}})
		}

		// Validate sink_table
		if strings.TrimSpace(transform.SinkTable) == "" {
			issues = append(issues, response.ValidationIssue{Code: "job.validation.transform_sink_table_required", Params: map[string]interface{}{"index": idx}})
		} else if !isValidTableName(transform.SinkTable) {
			issues = append(issues, response.ValidationIssue{Code: "job.validation.transform_sink_table_invalid", Params: map[string]interface{}{"index": idx, "value": transform.SinkTable}})
		}

		// Validate projection
		if strings.TrimSpace(transform.Projection) == "" {
			issues = append(issues, response.ValidationIssue{Code: "job.validation.transform_projection_required", Params: map[string]interface{}{"index": idx}})
		}

		if strings.TrimSpace(transform.IncrementalField) == "" && strings.TrimSpace(transform.RownumOrderField) == "" {
			issues = append(issues, response.ValidationIssue{Code: "job.validation.transform_paging_mode_required", Params: map[string]interface{}{"index": idx}})
		}

		if strings.TrimSpace(transform.IncrementalField) != "" && strings.TrimSpace(transform.RownumOrderField) != "" {
			issues = append(issues, response.ValidationIssue{Code: "job.validation.transform_paging_mode_conflict", Params: map[string]interface{}{"index": idx}})
		}

		// Validate format of incremental_field and rownum_order_field
		if transform.IncrementalField != "" && !isValidFieldName(transform.IncrementalField) {
			issues = append(issues, response.ValidationIssue{Code: "job.validation.transform_incremental_invalid", Params: map[string]interface{}{"index": idx, "value": transform.IncrementalField}})
		}

		if transform.IncrementalOrder != "" && !isValidIncrementalOrder(transform.IncrementalOrder) {
			issues = append(issues, response.ValidationIssue{Code: "job.validation.transform_incremental_order_invalid", Params: map[string]interface{}{"index": idx, "value": transform.IncrementalOrder}})
		}

		if transform.RownumOrderField != "" && !isValidFieldName(transform.RownumOrderField) {
			issues = append(issues, response.ValidationIssue{Code: "job.validation.transform_rownum_invalid", Params: map[string]interface{}{"index": idx, "value": transform.RownumOrderField}})
		}
	}

	return issues
}

func (v *JobValidator) validateProjectionSyntax(job *models.Job) []response.ValidationIssue {
	var issues []response.ValidationIssue

	for idx, transform := range job.Transforms {
		if transform == nil || strings.TrimSpace(transform.Projection) == "" {
			continue
		}

		issues = append(issues, validateProjection(transform.Projection, idx)...)
	}

	return issues
}

// validateWorkflowFunctions Validate WorkflowFunctions configuration
func (v *JobValidator) validateWorkflowFunctions(job *models.Job) []response.ValidationIssue {
	var issues []response.ValidationIssue

	for idx, wf := range job.WorkflowFunctions {
		if wf == nil {
			issues = append(issues, response.ValidationIssue{Code: "job.validation.workflow_nil", Params: map[string]interface{}{"index": idx}})
			continue
		}

		// Validate name
		if strings.TrimSpace(wf.Name) == "" {
			issues = append(issues, response.ValidationIssue{Code: "job.validation.workflow_name_required", Params: map[string]interface{}{"index": idx}})
		} else if !isValidFunctionName(wf.Name) {
			issues = append(issues, response.ValidationIssue{Code: "job.validation.workflow_name_invalid", Params: map[string]interface{}{"index": idx, "value": wf.Name}})
		}

		// Validate platform
		if strings.TrimSpace(wf.Platform) == "" {
			issues = append(issues, response.ValidationIssue{Code: "job.validation.workflow_platform_required", Params: map[string]interface{}{"index": idx}})
		} else {
			validPlatforms := map[string]bool{"dify": true, "n8n": true, "dpilot": true}
			if !validPlatforms[strings.ToLower(wf.Platform)] {
				issues = append(issues, response.ValidationIssue{Code: "job.validation.workflow_platform_invalid", Params: map[string]interface{}{"index": idx, "value": wf.Platform}})
			}
		}

		// Validate appid
		if strings.TrimSpace(wf.AppID) == "" {
			issues = append(issues, response.ValidationIssue{Code: "job.validation.workflow_appid_required", Params: map[string]interface{}{"index": idx}})
		}
	}

	return issues
}

// validateProjectionFunctions Validate if functions in Projection are defined in WorkflowFunctions
func (v *JobValidator) validateProjectionFunctions(job *models.Job) []response.ValidationIssue {
	var issues []response.ValidationIssue

	// Build function name mapping
	funcMap := make(map[string]bool)
	for _, wf := range job.WorkflowFunctions {
		if wf != nil && wf.Name != "" {
			funcMap[wf.Name] = true
		}
	}

	// Check projection in each transform
	for idx, transform := range job.Transforms {
		if transform == nil || transform.Projection == "" {
			continue
		}

		// Extract function calls from projection
		usedFuncs := extractFunctionsFromProjection(transform.Projection)
		for _, funcName := range usedFuncs {
			if !funcMap[funcName] {
				issues = append(issues, response.ValidationIssue{Code: "job.validation.projection_function_undefined", Params: map[string]interface{}{"index": idx, "name": funcName}})
			}
		}
	}

	return issues
}

func (v *JobValidator) validateWorkflowFunctionUniqueness(job *models.Job) []response.ValidationIssue {
	var issues []response.ValidationIssue
	seen := make(map[string]int)

	for idx, wf := range job.WorkflowFunctions {
		if wf == nil || strings.TrimSpace(wf.Name) == "" {
			continue
		}

		if firstIdx, exists := seen[wf.Name]; exists {
			issues = append(issues, response.ValidationIssue{
				Code: "job.validation.workflow_name_duplicate",
				Params: map[string]interface{}{
					"index":       idx,
					"value":       wf.Name,
					"first_index": firstIdx,
				},
			})
			continue
		}

		seen[wf.Name] = idx
	}

	return issues
}

func (v *JobValidator) validateWorkflowPlatformURLs(job *models.Job) []response.ValidationIssue {
	if v.config == nil {
		return nil
	}

	var issues []response.ValidationIssue

	if jobUsesWorkflowPlatform(job, "n8n") && !hasConfiguredN8NPlatformURL(v.config) {
		issues = append(issues, response.ValidationIssue{Code: "job.validation.n8n_platform_url_not_configured"})
	}

	if jobUsesAnyWorkflowPlatform(job, "dify", "dpilot") && !hasConfiguredDifyPlatformURL(v.config) {
		issues = append(issues, response.ValidationIssue{Code: "job.validation.dify_platform_url_not_configured"})
	}

	return issues
}

func jobUsesWorkflowPlatform(job *models.Job, platform string) bool {
	if job == nil {
		return false
	}

	for _, wf := range job.WorkflowFunctions {
		if wf != nil && strings.EqualFold(strings.TrimSpace(wf.Platform), platform) {
			return true
		}
	}

	return false
}

func jobUsesAnyWorkflowPlatform(job *models.Job, platforms ...string) bool {
	for _, platform := range platforms {
		if jobUsesWorkflowPlatform(job, platform) {
			return true
		}
	}

	return false
}

func hasConfiguredN8NPlatformURL(provider platformConfigProvider) bool {
	config, err := provider.GetN8NConfig()
	if err != nil {
		return false
	}

	return config != nil && strings.TrimSpace(config.PlatformURL) != ""
}

func hasConfiguredDifyPlatformURL(provider platformConfigProvider) bool {
	config, err := provider.GetDifyConfig()
	if err != nil {
		return false
	}

	return config != nil && strings.TrimSpace(config.PlatformURL) != ""
}

func ValidateJobStartWithDetails(jobContent string, provider platformConfigProvider) ([]response.ValidationIssue, error) {
	validator := NewJobValidator(jobContent)
	job, err := validator.validateYAMLFormat()
	if err != nil {
		return nil, err
	}

	var issues []response.ValidationIssue

	if basicIssues := validator.validateBasicFields(job); len(basicIssues) > 0 {
		issues = append(issues, basicIssues...)
	}

	if len(issues) == 0 {
		if connectionIssues := validator.validateDataSourceConnections(job); len(connectionIssues) > 0 {
			issues = append(issues, connectionIssues...)
		}
	}

	if provider != nil {
		if jobUsesWorkflowPlatform(job, "n8n") && !hasConfiguredN8NPlatformURL(provider) {
			issues = append(issues, response.ValidationIssue{Code: "job.start.n8n_platform_url_not_configured"})
		}

		if jobUsesAnyWorkflowPlatform(job, "dify", "dpilot") && !hasConfiguredDifyPlatformURL(provider) {
			issues = append(issues, response.ValidationIssue{Code: "job.start.dify_platform_url_not_configured"})
		}
	}

	return issues, nil
}

func ValidateJobStart(jobContent string, provider platformConfigProvider) error {
	issues, err := ValidateJobStartWithDetails(jobContent, provider)
	if err != nil {
		return err
	}

	if len(issues) == 0 {
		return nil
	}

	return errors.New(issues[0].Code)
}

// extractFunctionsFromProjection Extract function name from projection string
func extractFunctionsFromProjection(projection string) []string {
	var functions []string
	seen := make(map[string]bool)

	// Split fields by comma
	fields := strings.Split(projection, ",")

	for _, field := range fields {
		field = strings.TrimSpace(field)
		if field == "" || field == "*" {
			continue
		}

		// Find function call pattern: funcName(...)
		if idx := strings.Index(field, "("); idx > 0 {
			funcName := strings.TrimSpace(field[:idx])
			// Validate function name is valid (no spaces or special characters)
			if isValidFunctionName(funcName) && !seen[funcName] {
				functions = append(functions, funcName)
				seen[funcName] = true
			}
		}
	}

	return functions
}

func validateProjection(projection string, index int) []response.ValidationIssue {
	var issues []response.ValidationIssue

	for _, item := range splitProjection(projection) {
		normalized := strings.TrimSpace(item)
		if normalized == "" {
			issues = append(issues, response.ValidationIssue{
				Code:   "job.validation.projection_item_invalid",
				Params: map[string]interface{}{"index": index, "value": item},
			})
			continue
		}

		if normalized == "*" {
			continue
		}

		if strings.Contains(normalized, "(") || strings.Contains(normalized, ")") {
			issues = append(issues, validateProjectionFunctionItem(normalized, index)...)
			continue
		}

		if !isValidFieldName(normalized) {
			issues = append(issues, response.ValidationIssue{
				Code:   "job.validation.projection_field_invalid",
				Params: map[string]interface{}{"index": index, "value": normalized},
			})
		}
	}

	return issues
}

func validateProjectionFunctionItem(item string, index int) []response.ValidationIssue {
	var issues []response.ValidationIssue

	fullPattern := `^([A-Za-z0-9_]+)\(([^()]*)\)\s+as\s+(.+)$`
	if !matchesProjection(fullPattern, item) {
		aliasMissingPattern := `^([A-Za-z0-9_]+)\(([^()]*)\)$`
		if matchesProjection(aliasMissingPattern, item) {
			issues = append(issues, response.ValidationIssue{
				Code:   "job.validation.projection_function_alias_required",
				Params: map[string]interface{}{"index": index, "value": item},
			})
			return issues
		}

		issues = append(issues, response.ValidationIssue{
			Code:   "job.validation.projection_item_invalid",
			Params: map[string]interface{}{"index": index, "value": item},
		})
		return issues
	}

	funcName, argName, aliasName := parseProjectionFunctionItem(item)
	if !isValidFunctionName(funcName) {
		issues = append(issues, response.ValidationIssue{
			Code:   "job.validation.projection_item_invalid",
			Params: map[string]interface{}{"index": index, "value": item},
		})
	}

	if strings.TrimSpace(argName) == "" {
		issues = append(issues, response.ValidationIssue{
			Code:   "job.validation.projection_function_arg_required",
			Params: map[string]interface{}{"index": index, "value": item},
		})
	} else if !isValidFieldName(strings.TrimSpace(argName)) {
		issues = append(issues, response.ValidationIssue{
			Code:   "job.validation.projection_field_invalid",
			Params: map[string]interface{}{"index": index, "value": strings.TrimSpace(argName)},
		})
	}

	if !isValidFieldName(aliasName) {
		issues = append(issues, response.ValidationIssue{
			Code:   "job.validation.projection_alias_invalid",
			Params: map[string]interface{}{"index": index, "value": aliasName},
		})
	}

	return issues
}

func matchesProjection(pattern string, item string) bool {
	return mustCompileProjectionPattern(pattern).MatchString(item)
}

func parseProjectionFunctionItem(item string) (string, string, string) {
	matches := mustCompileProjectionPattern(`^([A-Za-z0-9_]+)\(([^()]*)\)\s+as\s+(.+)$`).FindStringSubmatch(item)
	if len(matches) != 4 {
		return "", "", ""
	}

	return matches[1], matches[2], strings.TrimSpace(matches[3])
}

func splitProjection(projection string) []string {
	var result []string
	start := 0
	depth := 0

	for i, ch := range projection {
		switch ch {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				result = append(result, projection[start:i])
				start = i + 1
			}
		}
	}

	result = append(result, projection[start:])
	return result
}

func mustCompileProjectionPattern(pattern string) *regexp.Regexp {
	return regexp.MustCompile(pattern)
}

// isValidFieldName Check if field name is valid
func isValidFieldName(name string) bool {
	if name == "" {
		return false
	}

	// Field name should only contain letters, numbers, and underscores
	for _, ch := range name {
		if !((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '_') {
			return false
		}
	}

	return true
}

// isValidFunctionName Check if function name is valid
func isValidFunctionName(name string) bool {
	if name == "" {
		return false
	}

	// Function name should only contain letters, numbers, and underscores
	for _, ch := range name {
		if !((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '_') {
			return false
		}
	}

	return true
}

func isValidIncrementalOrder(value string) bool {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "ASC", "DESC":
		return true
	default:
		return false
	}
}

func isValidTableName(name string) bool {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return false
	}

	parts := strings.Split(trimmed, ".")
	if len(parts) > 2 {
		return false
	}

	for _, part := range parts {
		if part == "" || !isValidFieldName(part) {
			return false
		}
	}

	return true
}

func isValidHost(value string) bool {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return false
	}

	if ip := net.ParseIP(trimmed); ip != nil {
		return true
	}

	parts := strings.Split(trimmed, ".")
	if len(parts) == 0 {
		return false
	}

	for _, part := range parts {
		if part == "" || len(part) > 63 {
			return false
		}
		if part[0] == '-' || part[len(part)-1] == '-' {
			return false
		}
		for _, ch := range part {
			if !((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '-') {
				return false
			}
		}
	}

	return len(trimmed) <= 253
}

// ValidateTableExists Validate if table exists (requires database connection)
// This method needs to be called with actual database connection
func ValidateTableExists(dbType string, ip string, port int, username string, password string, dbName string, tableName string) error {
	// Only basic validation here, actual table existence check needs to be done in business layer
	// Because it requires actual database connection and authentication

	if strings.TrimSpace(tableName) == "" {
		return errors.New("table name cannot be empty")
	}

	// Validate table name format
	if !isValidTableName(tableName) {
		return fmt.Errorf("invalid table name format: %s", tableName)
	}

	return nil
}

// ValidateTableSchema Validate if table schema matches projection
// This method needs to be called with actual database connection
func ValidateTableSchema(dbType string, ip string, port int, username string, password string, dbName string, tableName string, requiredFields []string) error {
	// Only basic validation here, actual schema check needs to be done in business layer
	// Because it requires actual database connection and authentication

	if len(requiredFields) == 0 {
		return errors.New("required field list cannot be empty")
	}

	return nil
}

// ParseProjectionFields Parse all field names from projection string
func ParseProjectionFields(projection string) []string {
	var fields []string

	// Split by comma
	parts := strings.Split(projection, ",")

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		// Skip if it's *
		if part == "*" {
			continue
		}

		// If contains function call, extract source field
		if idx := strings.Index(part, "("); idx > 0 {
			// Find closing parenthesis
			if closeIdx := strings.Index(part[idx:], ")"); closeIdx > 0 {
				// Extract field name inside parentheses
				sourceField := strings.TrimSpace(part[idx+1 : idx+closeIdx])
				if sourceField != "" {
					fields = append(fields, sourceField)
				}
			}
		} else {
			// Normal field, may contain as alias
			if asIdx := strings.Index(strings.ToLower(part), " as "); asIdx > 0 {
				fieldName := strings.TrimSpace(part[:asIdx])
				fields = append(fields, fieldName)
			} else {
				fields = append(fields, part)
			}
		}
	}

	return fields
}

// ValidateJobContent is a convenience function for validating job content
func ValidateJobContent(jobContent string) ([]response.ValidationIssue, error) {
	validator := NewJobValidator(jobContent)
	errors := validator.ValidateJob()
	return errors, nil
}

func ValidateJobContentWithPlatformConfig(jobContent string, provider platformConfigProvider) ([]response.ValidationIssue, error) {
	validator := NewJobValidatorWithPlatformConfig(jobContent, provider)
	errors := validator.ValidateJob()
	return errors, nil
}