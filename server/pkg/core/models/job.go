package models

type WfFunction struct {
	FuncName    string
	SourceField string
	SinkField   string
	Platform    string // Workflow platform name, corresponds to WorkflowFunction.Platform
}

type Projection struct {
	Id          int
	Projection  string
	SelectStat  string
	WfFunctions []*WfFunction
}

// Job represents the entire job configuration
type Job struct {
	Source            *DataSource         `yaml:"source"`
	Sink              *DataSource         `yaml:"sink"`
	Transforms        []*Transform        `yaml:"transforms"`
	WorkflowFunctions []*WorkflowFunction `yaml:"workflow_functions"`

	id int
}

func (m *Job) GetId() int {
	return m.id
}

func (m *Job) SetId(id int) {
	m.id = id
}

// GetProjections - parses Transform.Projection string
// // Reference conf/job.yaml file format:
// 1. Current Transform and parameter allFunctions belong to the same models.Job instance
// 2. If all functions required by Transform.Projection appear in allFunctions, only return functions from Transform
// 3. If functions from Transform.Projection do not appear in allFunctions, return error
// // Job.Transform.Projection format:
// 1. "id, name, score" - no functions used
// 2. "id, name, score, math_add_dpilot(score) as score" - uses math_add_dpilot function, field name is score
// 3. "*, math_add_dpilot(score) as score1, math_add_n8n(score) as score2" - uses math_add_dpilot function, field name score; uses math_add_n8n function, field name score
func (m *Job) GetProjections() []*Projection {
	if m.Transforms == nil {
		return nil
	}

	projections := make([]*Projection, 0, len(m.Transforms))

	for idx, transform := range m.Transforms {
		if transform == nil {
			continue
		}

		projection := &Projection{
			Id:          idx,
			Projection:  transform.Projection,
			SelectStat:  "",
			WfFunctions: make([]*WfFunction, 0),
		}

		// Parse projection string
		selectStat, funcMap, err := transform.GetFunctions(m.WorkflowFunctions)
		if err != nil {
			// If parse error, skip this transform
			continue
		}

		projection.SelectStat = selectStat

		// Convert function map to WfFunction list
		for funcName, sourceField := range funcMap {
			// Find corresponding sink field (extract from projection)
			sinkField := ExtractSinkField(transform.Projection, funcName)

			// Find corresponding WorkflowFunction to get Platform
			platform := ""
			for _, wf := range m.WorkflowFunctions {
				if wf != nil && wf.Name == funcName {
					platform = wf.Platform
					break
				}
			}

			wfFunc := &WfFunction{
				FuncName:    funcName,
				SourceField: sourceField,
				SinkField:   sinkField,
				Platform:    platform,
			}
			projection.WfFunctions = append(projection.WfFunctions, wfFunc)
		}

		projections = append(projections, projection)
	}

	return projections
}

// extractSinkField - extracts output field name corresponding to function from projection string
// Example: "math_add_dpilot(score) as score1" returns "score1"
func ExtractSinkField(projection string, funcName string) string {
	// Simple implementation: find funcName(xxx) as yyy pattern
	// Need to parse projection string here
	start := 0
	for {
		idx := indexFrom(projection, funcName+"(", start)
		if idx == -1 {
			break
		}

		// Find corresponding closing parenthesis
		parenIdx := indexFrom(projection, ")", idx)
		if parenIdx == -1 {
			break
		}

		// Find 'as' keyword after closing parenthesis (need to handle multiple spaces)
		afterParen := parenIdx + 1

		// Skip spaces
		for afterParen < len(projection) && (projection[afterParen] == ' ' || projection[afterParen] == '\t') {
			afterParen++
		}

		// Check if it's 'as' keyword
		if afterParen+2 <= len(projection) && projection[afterParen:afterParen+2] == "as" {
			// Ensure 'as' is followed by space or end
			if afterParen+2 >= len(projection) || projection[afterParen+2] == ' ' || projection[afterParen+2] == '\t' {
				// Skip 'as' and following spaces
				fieldStart := afterParen + 2
				for fieldStart < len(projection) && (projection[fieldStart] == ' ' || projection[fieldStart] == '\t') {
					fieldStart++
				}

				// Extract field name (until comma or end)
				fieldEnd := fieldStart
				for fieldEnd < len(projection) && projection[fieldEnd] != ',' {
					fieldEnd++
				}

				if fieldEnd > fieldStart {
					return trim(projection[fieldStart:fieldEnd])
				}
			}
		}

		start = parenIdx + 1
	}

	return ""
}

// Helper function
func indexFrom(s, substr string, start int) int {
	if start >= len(s) {
		return -1
	}
	idx := -1
	for i := start; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			idx = i
			break
		}
	}
	return idx
}

func trim(s string) string {
	start := 0
	end := len(s)

	for start < end && (s[start] == ' ' || s[start] == '\t' || s[start] == '\n') {
		start++
	}

	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\n') {
		end--
	}

	return s[start:end]
}

// DataSource represents data source connection information
type DataSource struct {
	Type     string `yaml:"type"`     // Data source type: mysql, postgres, doris
	Ip       string `yaml:"ip"`       // Data source IP address
	Port     int    `yaml:"port"`     // Data source port
	Username string `yaml:"username"` // Username
	Password string `yaml:"password"` // Password
}

// Transform represents data transformation rules, description as follows
// 1. source_table is a table in source data source, table to export data from
// 2. sink_table is a table in sink data source, table to import data to
// 3. projection is field mapping relationship between source_table and sink_table
// 4. filter is filter condition when exporting data from source_table
// 5. incremental_field and incremental_order are for pagination when querying large tables; incremental_field is monotonically increasing field in source_table
// 6. rownum_order_field is used to create __row_num when building temp table, similar to "ROW_NUMBER() OVER (ORDER BY uuid) AS __row_num"
type Transform struct {
	SourceTable      string `yaml:"source_table"`       // Source table in source data source, data is copied from this table
	SinkTable        string `yaml:"sink_table"`         // Target table in sink data source, data is copied to this table
	Projection       string `yaml:"projection"`         // Field mapping relationship between source_table and sink_table
	Filter           string `yaml:"filter"`             // Filter condition when exporting data from source_table
	IncrementalField string `yaml:"incremental_field"`  // Monotonically increasing field name in source_table, for pagination when querying large tables
	IncrementalOrder string `yaml:"incremental_order"`  // Sorting rule when querying incremental_field field, default ascending ASC
	RownumOrderField string `yaml:"rownum_order_field"` // Used to create __row_num when building temp table, similar to "ROW_NUMBER() OVER (ORDER BY uuid) AS __row_num"
	Description      string `yaml:"description"`        // Description information
}

// GetSelectFields - extracts field list to query from source table from Projection
// Does not perform function validation, only parses fields
// return
// - string - field list needed in SELECT statement (removes function call part)
func (m *Transform) GetSelectFields() string {
	if m.Projection == "" {
		return "*"
	}

	selectFields := make([]string, 0)

	// Split fields by comma
	fields := splitByComma(m.Projection)

	for _, field := range fields {
		field = trim(field)
		if field == "" {
			continue
		}

		// Check if contains function call (format: func_name(field_name) as alias)
		if parenIdx := indexFrom(field, "(", 0); parenIdx > 0 {
			// Find closing parenthesis
			closeParenIdx := indexFrom(field, ")", parenIdx)
			if closeParenIdx == -1 {
				// Format error, keep original field
				selectFields = append(selectFields, field)
				continue
			}

			// Extract parameter (source field name)
			sourceField := trim(field[parenIdx+1 : closeParenIdx])

			// Only keep source field in SELECT statement
			selectFields = append(selectFields, sourceField)
		} else {
			// Normal field, add directly
			selectFields = append(selectFields, field)
		}
	}

	// Build SELECT statement
	selectStat := joinFields(selectFields)
	if selectStat == "" {
		return "*"
	}

	return selectStat
}

// GetFunctions - queries Function list used by current Transform
// allFunctions - all function functions
// return
// - string - processed SELECT statement (removes function call part)
// - map[string]string - key is function name, value is input table field name
// - error - if there's an error, returns valid error
// // Reference conf/job.yaml file format:
// 1. Current Transform and parameter allFunctions belong to the same models.Job instance
// 2. If all functions required by Transform.Projection appear in allFunctions, only return functions from Transform
// 3. If functions from Transform.Projection do not appear in allFunctions, return error
// // Transform.Projection format:
// 1. "id, name, score" - no functions used
// 2. "id, name, score, math_add_dpilot(score) as score" - uses math_add_dpilot function, field name is score
// 3. "*, math_add_dpilot(score) as score1, math_add_n8n(score) as score2" - uses math_add_dpilot function, field name score; uses math_add_n8n function, field name score
func (m *Transform) GetFunctions(allFunctions []*WorkflowFunction) (string, map[string]string, error) {
	if m.Projection == "" {
		return "", make(map[string]string), nil
	}

	// Create function name to function object mapping for easy lookup
	funcMap := make(map[string]*WorkflowFunction)
	for _, f := range allFunctions {
		if f != nil {
			funcMap[f.Name] = f
		}
	}

	// Parse projection string, extract function calls
	result := make(map[string]string)
	selectFields := make([]string, 0)

	// Split fields by comma
	fields := splitByComma(m.Projection)

	for _, field := range fields {
		field = trim(field)
		if field == "" {
			continue
		}

		// Check if contains function call (format: func_name(field_name) as alias)
		if parenIdx := indexFrom(field, "(", 0); parenIdx > 0 {
			// Extract function name
			funcName := trim(field[:parenIdx])

			// Find closing parenthesis
			closeParenIdx := indexFrom(field, ")", parenIdx)
			if closeParenIdx == -1 {
				// Format error, skip
				selectFields = append(selectFields, field)
				continue
			}

			// Extract parameter (source field name)
			sourceField := trim(field[parenIdx+1 : closeParenIdx])

			// Check if function is in allFunctions
			if _, exists := funcMap[funcName]; !exists {
				// Function doesn't exist, return error
				return "", nil, &FunctionNotFoundError{FuncName: funcName}
			}

			// Record function and source field mapping
			result[funcName] = sourceField

			// Only keep source field in SELECT statement
			selectFields = append(selectFields, sourceField)
		} else {
			// Normal field, add directly
			selectFields = append(selectFields, field)
		}
	}

	// Build SELECT statement
	selectStat := joinFields(selectFields)

	return selectStat, result, nil
}

// FunctionNotFoundError represents function not found error
type FunctionNotFoundError struct {
	FuncName string
}

func (e *FunctionNotFoundError) Error() string {
	return "function not found: " + e.FuncName
}

// splitByComma splits string by comma
func splitByComma(s string) []string {
	result := make([]string, 0)
	start := 0
	inParens := 0

	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			inParens++
		case ')':
			inParens--
		case ',':
			if inParens == 0 {
				result = append(result, s[start:i])
				start = i + 1
			}
		}
	}

	// Add last field
	if start < len(s) {
		result = append(result, s[start:])
	}

	return result
}

// joinFields joins field list
func joinFields(fields []string) string {
	if len(fields) == 0 {
		return ""
	}

	result := fields[0]
	for i := 1; i < len(fields); i++ {
		result += ", " + fields[i]
	}

	return result
}

// WorkflowFunction represents workflow function configuration information
// workflow as function mechanism, this project simulates calls to workflows like dify/n8n/dpilot as function calls
type WorkflowFunction struct {
	Name     string `yaml:"name"`     // Simulated function name
	Platform string `yaml:"platform"` // Workflow platform name, only accepts values dify, n8n, or dpilot
	AppID    string `yaml:"appid"`    // Workflow ID

	apiKey string
	result map[string]any
}

func (m *WorkflowFunction) SetApiKey(apiKey string) {
	m.apiKey = apiKey
}

func (m *WorkflowFunction) GetApiKey() string {
	return m.apiKey
}