package dify

type DifyTaskOutputContext struct {
	task *DifyTask
}

func NewDifyTaskOutputContext(task *DifyTask) *DifyTaskOutputContext {
	return &DifyTaskOutputContext{task: task}
}

func (c *DifyTaskOutputContext) GetTaskId() int64 {
	return c.task.TaskId
}

func (c *DifyTaskOutputContext) GetOutputValue() interface{} {
	return c.task.GetOutputValue()
}

func (c *DifyTaskOutputContext) GetOutputs() interface{} {
	return c.task.GetOutputs()
}
