package inter

import "github.com/sohu-mptc/dpilot/server/pkg/core/storage/data/datamodel"

type TaskGroup interface {
	AddTask(taskId int64, dataRecord *datamodel.DataRecord)
	GetTask(taskId int64) interface{}
	RemoveTask(taskId int64)
	RecycleObsoleteTasks()
	GetFieldName() string
	InformTaskOutputDone(taskId int64, err error)

	// SelectTaskToOutput returns nil if no task ready
	SelectTaskToOutput() TaskOutputContext

	// Progress tracking methods
	GetProcessingTaskCount() int64
	GetCompletedTaskCount() int64
	GetSuccessTaskCount() int64
	GetFailedTaskCount() int64
}

// TaskOutputContext provides a unified interface for output data
type TaskOutputContext interface {
	GetTaskId() int64
	GetOutputValue() interface{}
	GetOutputs() interface{}
}
