package nodes

type GraphCodeNodeDataVariable struct {
	Variable      string `json:"variable"`
	ValueSelector []any  `json:"value_selector,omitempty"`
}

type GraphCodeNodeDataOutputItem struct {
	Type     string `json:"type"`
	Children any    `json:"children,omitempty"`
}

type GraphCodeNodeData struct {
	CodeLanguage string `json:"code_language"`
	Code         string `json:"code"`

	Variables []*GraphCodeNodeDataVariable            `json:"variables"`
	Outputs   map[string]*GraphCodeNodeDataOutputItem `json:"outputs,omitempty"`

	ErrorStrategy string                  `json:"error_strategy,omitempty"`
	DefaultValue  []GraphDefaultValueNode `json:"default_value,omitempty"`
}

type GraphDefaultValueNode struct {
	Type  string `json:"type"`
	Value string `json:"value,omitempty"`
	Key   string `json:"key"`
}
