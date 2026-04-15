package constant

type ToolType int

const (
	Time ToolType = iota
)

func (m ToolType) String() string {
	switch m {
	case Time:
		return "time"
	default:
		return "unknown"
	}
}
