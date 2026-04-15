package constant

type Operation int

const (
	And Operation = iota
	Or
	Equal
	NotEqual
	Greater
	Less
	GreaterEqual
	LessEqual
	NotEmpty
	Empty
	Contains
	NotContains
	AllOf
	StartWith
	EndWith
	Is
	IsNot
	Exists
	NotExists
	In
	NotIn
)

func (m Operation) String() string {
	switch m {
	case And:
		return "and"
	case Or:
		return "or"
	case Equal:
		return "="
	case NotEqual:
		return "≠"
	case Greater:
		return ">"
	case Less:
		return "<"
	case GreaterEqual:
		return "≥"
	case LessEqual:
		return "≤"
	case NotEmpty:
		return "not empty"
	case Empty:
		return "empty"
	case Contains:
		return "contains"
	case NotContains:
		return "not contains"
	case AllOf:
		return "all of"
	case StartWith:
		return "start with"
	case EndWith:
		return "end with"
	case Is:
		return "is"
	case IsNot:
		return "is not"
	case Exists:
		return "exists"
	case NotExists:
		return "not exists"
	case In:
		return "in"
	case NotIn:
		return "not in"
	default:
		return "unknown"
	}
}
