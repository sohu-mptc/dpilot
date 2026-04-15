package base

// BaseTool is an interface that defines the basic structure and behavior of a tool in a workflow.
type BaseTool interface {
	RunTool() (any, error)
}
