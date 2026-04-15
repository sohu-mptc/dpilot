package nodes

type GraphIterationNodeData struct {
	Id               string   `json:"id"`
	Type             string   `json:"type"`
	Title            string   `json:"title"`
	StartNodeId      string   `json:"start_node_id"`
	IteratorSelector []string `json:"iterator_selector"`
	OutputSelector   []string `json:"output_selector"`
	IsParallel       bool     `json:"is_parallel"`
	ParallelNums     int      `json:"parallel_nums"`
	ErrorHandleMode  string   `json:"error_handle_mode"`
	IsInIteration    bool     `json:"isInIteration"`
}
