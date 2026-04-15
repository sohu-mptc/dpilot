package datamodel

import (
	"regexp"
	"sync"

	"k8s.io/klog/v2"
)

type Field struct {
	value any
	done  bool
}

type DataRecord struct {
	Inputs map[string]any
	Fields map[string]*Field
	sync.Mutex
}

func NewDataRecord(projection string, inputs map[string]any) *DataRecord {
	return initialize(projection, inputs)
}

// initialize - Initialize DataRecord
// projection format:
// - 1. "id, name, score" - No functions used
// - 2. "id, name, score, math_add_dpilot(score) as score" - Uses math_add_dpilot function, field name is score
// - 3. "*, math_add_dpilot(score) as score1, math_add_n8n(score) as score2" - Uses math_add_dpilot function, field name score; uses math_add_n8n function, field name score
// inputData: raw data queried from database
func initialize(projection string, inputs map[string]any) *DataRecord {
	rawData := make(map[string]any)
	fieldData := make(map[string]*Field)

	// Write all data from inputs to Inputs
	for key, value := range inputs {
		rawData[key] = value
	}

	// Parse all "math_add_dpilot(score) as score1" parts in projection
	// Use regex to match pattern "funcName(param) as alias"
	// Match pattern: funcName(param) as alias
	pattern := regexp.MustCompile(`\w+\([^)]+\)\s+as\s+(\w+)`)
	matches := pattern.FindAllStringSubmatch(projection, -1)

	for _, match := range matches {
		if len(match) > 1 {
			fieldName := match[1]
			fieldData[fieldName] = &Field{value: nil, done: false}
		}
	}

	return &DataRecord{
		Inputs: rawData,
		Fields: fieldData,
	}
}

func (m *DataRecord) SetFieldValue(fieldName string, value any) {
	m.Lock()
	defer m.Unlock()
	if fieldData, found := m.Fields[fieldName]; found {
		fieldData.value = value
		fieldData.done = true
		klog.InfoS("SetFieldValueDone", "fieldName", fieldName, "value", value, "done", true)
	} else {
		klog.ErrorS(nil, "InvalidFieldName", "FieldName", fieldName)
	}
}

func (m *DataRecord) IsDone() bool {
	m.Lock()
	defer m.Unlock()
	for _, fieldData := range m.Fields {
		if !fieldData.done {
			return false
		}
	}
	return true
}

func (m *DataRecord) GetOutput() map[string]any {
	output := make(map[string]any)
	m.Lock()
	defer m.Unlock()
	for name, value := range m.Inputs {
		output[name] = value
	}
	for fieldName, fieldData := range m.Fields {
		if !fieldData.done {
			klog.ErrorS(nil, "FieldValueNotReady", "FieldName", fieldName)
			continue
		}
		output[fieldName] = fieldData.value
	}
	return output
}