package types

type DifyNodeEvent string

const (
	DifyNodeEventWorkflowStarted  DifyNodeEvent = "workflow_started"
	DifyNodeEventWorkflowFinished               = "workflow_finished"
	DifyNodeEventNodeStarted                    = "node_started"
	DifyNodeEventNodeFinished                   = "node_finished"
	DifyNodeEventTtsFinished                    = "tts_message_end"
)

type DifyNodeType string

const (
	DifyNodeTypeAnswer             DifyNodeType = "answer"
	DifyNodeTypeBase                            = "base"
	DifyNodeTypeCode                            = "code"
	DifyNodeTypeDocumentExtractor               = "document_extractor"
	DifyNodeTypeEnd                             = "end"
	DifyNodeTypeEvent                           = "event"
	DifyNodeTypeHttpRequest                     = "http_request"
	DifyNodeTypeIfElse                          = "if_else"
	DifyNodeTypeIteration                       = "iteration"
	DifyNodeTypeIterationStart                  = "iteration_start"
	DifyNodeTypeKnowledgeRetrieval              = "knowledge_retrieval"
	DifyNodeTypeListOperator                    = "list_operator"
	DifyNodeTypeLLm                             = "llm"
	DifyNodeTypeLoop                            = "loop"
	DifyNodeTypeParameterExtractor              = "parameter_extractor"
	DifyNodeTypeQuestionClassifier              = "question_classifier"
	DifyNodeTypeStart                           = "start"
	DifyNodeTypeTemplateTransform               = "template_transform"
	DifyNodeTypeTool                            = "tool"
	DifyNodeTypeVariableAggregator              = "variable_aggregator"
	DifyNodeTypeVariableAssigner                = "variable_assigner"
)

type DifyNodeStatus string

const (
	DifyNodeStatusSucceeded        DifyNodeStatus = "succeeded"
	DifyNodeStatusPartialSucceeded                = "partial-succeeded"
	DifyNodeStatusFailed                          = "failed"
)
