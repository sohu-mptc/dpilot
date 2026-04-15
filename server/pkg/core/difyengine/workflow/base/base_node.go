package base

import (
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
)

// BaseNode is an interface that defines the basic structure and behavior of a node in a workflow.
type BaseNode interface {
	GetId() string
	GetNodeType() constant.NodeType
	GetTitle() string
	Run() error
}
