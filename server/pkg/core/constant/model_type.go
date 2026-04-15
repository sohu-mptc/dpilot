package constant

type ModelType int

const (
	UNKNOWN ModelType = iota
	LLM
)

func FromModelTypeString(v string) ModelType {
	switch v {
	case "text-generation":
		return LLM
	default:
		return UNKNOWN
	}
}
