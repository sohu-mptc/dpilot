package pgmodels

type JobEntity struct {
	Id           string `json:"id"`
	Owner        string `json:"owner"`
	Name         string `json:"name"`
	AppId        string `json:"app_id"`
	InputTable   string `json:"input_table"`
	InputColumn  string `json:"input_column"`
	Filter       string `json:"filter"`
	OutputTable  string `json:"output_table"`
	OutputColumn string `json:"output_column"`
	RawSQL       string `json:"raw_sql"`
}
