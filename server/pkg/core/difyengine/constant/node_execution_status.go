package constant

type NodeExecutionStatus int

const (
	NodeExecutionRunning NodeExecutionStatus = iota
	NodeExecutionSucceeded
	NodeExecutionFailed
)

func (m NodeExecutionStatus) String() string {
	switch m {
	case NodeExecutionRunning:
		return "running"
	case NodeExecutionSucceeded:
		return "succeeded"
	case NodeExecutionFailed:
		return "failed"
	default:
		return "none"
	}
}
