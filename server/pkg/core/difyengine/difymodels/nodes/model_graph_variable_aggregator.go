package nodes

type GraphVariableAggregatorData struct {
	Id               string               `json:"id"`
	Type             string               `json:"type"`
	Variables        [][]string           `json:"variables"`
	OutputType       string               `json:"output_type"`
	AdvancedSettings *AdvancedSettingData `json:"advanced_settings"`
}

type AdvancedSettingData struct {
	GroupEnabled bool         `json:"group_enabled"`
	Groups       []*GroupData `json:"groups"`
}

type GroupData struct {
	OutputType string     `json:"output_type"`
	Variables  [][]string `json:"variables"`
	GroupName  string     `json:"group_name"`
	GroupId    string     `json:"groupId"`
}
