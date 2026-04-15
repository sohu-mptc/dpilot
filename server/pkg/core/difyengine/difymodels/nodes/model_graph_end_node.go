package nodes

type GraphEndNodeDataOutput struct {
	Variable      string `json:"variable"`
	ValueSelector []any  `json:"value_selector,omitempty"`
}

type GraphEndNodeData struct {
	Outputs []*GraphEndNodeDataOutput `json:"outputs"`
}
