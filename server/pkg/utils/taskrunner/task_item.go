package taskrunner

import (
	"runtime"

	"k8s.io/klog/v2"
)

type taskItem struct {
	id         TaskItemId
	closure    TaskClosure
	isRunning  bool
	taskRunner *TaskRunner
}

func (m *taskItem) run() {
	defer func() {
		if r := recover(); r != nil {
			klog.Errorf("PanicHappenedInTaskItem r:%+v", r)
			printStack()
			m.taskRunner.removeTask(m.id)
		}
	}()
	m.closure.Run()
	m.taskRunner.removeTask(m.id)
}

func printStack() {
	buf := make([]byte, 1024)
	n := runtime.Stack(buf, false)
	klog.InfoS("Current goroutine stack trace:", "Stacks", string(buf[:n]))
}
