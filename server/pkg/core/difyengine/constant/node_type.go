package constant

type NodeType int

const (
	Start NodeType = iota
	End
	Answer
	Llm
	KnowledgeRetrieval
	IfElse
	Code
	TemplateTransform
	QuestionClassifier
	HttpRequest
	Tool
	VariableAggregator
	VariableAssigner
	Loop
	Iteration
	IterationStart
	ParameterExtractor
	ConversationVariableAssigner
	ListOperator

	Unknown
)

func (m NodeType) String() string {
	switch m {
	case Start:
		return "start"
	case End:
		return "end"
	case Answer:
		return "answer"
	case Llm:
		return "llm"
	case KnowledgeRetrieval:
		return "knowledge-retrieval"
	case IfElse:
		return "if-else"
	case Code:
		return "code"
	case TemplateTransform:
		return "template-transform"
	case QuestionClassifier:
		return "question-classifier"
	case HttpRequest:
		return "http-request"
	case Tool:
		return "tool"
	case VariableAggregator:
		return "variable-aggregator"
	case VariableAssigner:
		return "variable-assigner"
	case Loop:
		return "loop"
	case Iteration:
		return "iteration"
	case IterationStart:
		return "iteration-start" // fake start node for iteration
	case ParameterExtractor:
		return "parameter-extractor"
	case ConversationVariableAssigner:
		return "assigner"
	case ListOperator:
		return "list-operator"
	default:
		return "unknown"
	}
}

func ConvertToNodeType(nodeType string) NodeType {
	switch nodeType {
	case Start.String():
		return Start
	case End.String():
		return End
	case Answer.String():
		return Answer
	case Llm.String():
		return Llm
	case KnowledgeRetrieval.String():
		return KnowledgeRetrieval
	case IfElse.String():
		return IfElse
	case Code.String():
		return Code
	case TemplateTransform.String():
		return TemplateTransform
	case QuestionClassifier.String():
		return QuestionClassifier
	case HttpRequest.String():
		return HttpRequest
	case Tool.String():
		return Tool
	case VariableAggregator.String():
		return VariableAggregator
	case VariableAssigner.String():
		return VariableAssigner
	case Loop.String():
		return Loop
	case Iteration.String():
		return Iteration
	case IterationStart.String():
		return IterationStart
	case ParameterExtractor.String():
		return ParameterExtractor
	case ConversationVariableAssigner.String():
		return ConversationVariableAssigner
	case ListOperator.String():
		return ListOperator
	default:
		return Start
	}
}
