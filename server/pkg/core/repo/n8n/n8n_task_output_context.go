package n8n

type N8NTaskOutputContext struct {
	task *N8NTask
}

func NewN8NTaskOutputContext(task *N8NTask) *N8NTaskOutputContext {
	return &N8NTaskOutputContext{task: task}
}

func (c *N8NTaskOutputContext) GetTaskId() int64 {
	return c.task.TaskId
}

func (c *N8NTaskOutputContext) GetOutputValue() interface{} {
	return c.task.GetOutputValue()
}

func (c *N8NTaskOutputContext) GetOutputs() interface{} {
	return c.task.GetOutputs()
}
