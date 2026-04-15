package nodes

type GraphListOperatorNodeFilterCondition struct {
	Key                string `json:"key"`
	ComparisonOperator string `json:"comparison_operator"`
	Value              string `json:"value"`
}

type GraphListOperatorNodeFilter struct {
	Enabled    bool                                   `json:"enabled"`
	Conditions []GraphListOperatorNodeFilterCondition `json:"conditions"`
}

type GraphListOperatorNodeExtract struct {
	Enabled bool   `json:"enabled"`
	Series  string `json:"series"`
}

type GraphListOperatorNodeOrder struct {
	Enabled bool   `json:"enabled"`
	Key     string `json:"key"`
	Value   string `json:"value"`
}

type GraphListOperatorNodeLimiter struct {
	Enabled bool `json:"enabled"`
	Size    int  `json:"size"`
}

type GraphListOperatorNodeData struct {
	Type        string                        `json:"type"`
	Title       string                        `json:"title"`
	Variable    []string                      `json:"variable"`
	FilterBy    *GraphListOperatorNodeFilter  `json:"filter_by"`
	ExtractBy   *GraphListOperatorNodeExtract `json:"extract_by"`
	OrderBy     *GraphListOperatorNodeOrder   `json:"order_by"`
	Limit       *GraphListOperatorNodeLimiter `json:"limit"`
	VarType     string                        `json:"var_type"`
	ItemVarType string                        `json:"item_var_type"`
}
