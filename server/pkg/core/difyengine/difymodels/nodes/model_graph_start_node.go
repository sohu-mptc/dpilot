package nodes

type GraphStartNodeDataVariable struct {
	Variable  string   `json:"variable"`
	Label     string   `json:"label,omitempty"`
	Type      string   `json:"type,omitempty"`
	MaxLength int      `json:"max_length,omitempty"`
	Required  bool     `json:"required,omitempty"`
	Options   []string `json:"options,omitempty"`
}

type GraphStartNodeData struct {
	Variables []*GraphStartNodeDataVariable `json:"variables"`
}
