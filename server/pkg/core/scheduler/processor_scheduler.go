package scheduler

import (
	"sync"
	"sync/atomic"

	"github.com/sohu-mptc/dpilot/server/cmd/dpilot/app/configuration"
	"github.com/sohu-mptc/dpilot/server/pkg/core/processor"
	"github.com/sohu-mptc/dpilot/server/pkg/core/recycle"
	"github.com/sohu-mptc/dpilot/server/pkg/utils/taskrunner"
	"github.com/sohu-mptc/dpilot/server/pkg/utils/timeutils"
	"k8s.io/klog/v2"
)

type ProcessorPeriodTaskType int

const (
	ApproachDataIOTask = iota + 1
	ApproachNodeRunTask
	ApproachDifyTask
	ApproachN8NTask
	RecycleLogFilesTask
	ApproachJobPriorityTask
)

type ProcessorPeriodTaskClosure struct {
	scheduler           *ProcessorPeriodScheduler
	taskType            ProcessorPeriodTaskType
	isRunning           int32
	lastExecuteTimeInMs int64
	intervalInMs        int64
}

func (m *ProcessorPeriodTaskClosure) Run() {
	exec, found := m.scheduler.taskMap[m.taskType]
	if !found {
		return
	}
	exec(m)
}

type ProcessorPeriodScheduler struct {
	started    bool
	flags      *configuration.Config
	taskRunner *taskrunner.TaskRunner
	mutex      sync.Mutex
	taskMap    map[ProcessorPeriodTaskType]func(closure *ProcessorPeriodTaskClosure)

	processorMgr *processor.DPilotProcessorManager

	// recycleProcessor *processor.RecycleProcessorManager
	recycleProcessor *recycle.RecycleProcessorManager
}

func NewProcessorPeriodScheduler(
	processorMgr *processor.DPilotProcessorManager,
	recycleProcessor *recycle.RecycleProcessorManager,
	flags *configuration.Config) *ProcessorPeriodScheduler {
	return &ProcessorPeriodScheduler{
		started:          false,
		flags:            flags,
		processorMgr:     processorMgr,
		recycleProcessor: recycleProcessor,
		taskMap:          make(map[ProcessorPeriodTaskType]func(closure *ProcessorPeriodTaskClosure), 0),
	}
}

func (m *ProcessorPeriodScheduler) Start() {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if m.started {
		klog.InfoS("TriggerPeriodScheduler has already started, do not need start again!")
		return
	}
	m.started = true

	// schedule all period tasks
	m.taskRunner = taskrunner.NewTaskRunner("SchedulerPeriodScheduler", 10)

	// period tasks
	m.addRepeatingTask(ApproachDataIOTask, m.approachDataIOTask, m.flags.ApproachDataIOProcessorIntervalInMs)
	m.addRepeatingTask(ApproachNodeRunTask, m.approachNodeRunTask, m.flags.ApproachNodeRunProcessorIntervalInMs)
	m.addRepeatingTask(ApproachDifyTask, m.approachDifyTask, m.flags.ApproachNodeRunProcessorIntervalInMs)
	m.addRepeatingTask(ApproachN8NTask, m.approachN8NTask, m.flags.ApproachNodeRunProcessorIntervalInMs)

	// recycle tasks
	m.addRepeatingTask(RecycleLogFilesTask, m.recycleServiceLogFilesTask, m.flags.RecycleLogFilesIntervalInMs)

	// start TaskRunner
	m.taskRunner.Startup()
	klog.InfoS("PeriodScheduler started!")
}

func (m *ProcessorPeriodScheduler) approachDataIOTask(closure *ProcessorPeriodTaskClosure) {
	if !taskExecutionCheck(&closure.isRunning, closure.lastExecuteTimeInMs, closure.intervalInMs) {
		return
	}
	m.processorMgr.FetchApproachDataIOProcessor().Process()
	postRunTask(&closure.isRunning, &closure.lastExecuteTimeInMs)
}

func (m *ProcessorPeriodScheduler) approachNodeRunTask(closure *ProcessorPeriodTaskClosure) {
	if !taskExecutionCheck(&closure.isRunning, closure.lastExecuteTimeInMs, closure.intervalInMs) {
		return
	}
	m.processorMgr.FetchApproachNodeRunProcessor().Process()
	postRunTask(&closure.isRunning, &closure.lastExecuteTimeInMs)
}

func (m *ProcessorPeriodScheduler) approachDifyTask(closure *ProcessorPeriodTaskClosure) {
	if !taskExecutionCheck(&closure.isRunning, closure.lastExecuteTimeInMs, closure.intervalInMs) {
		return
	}
	m.processorMgr.FetchApproachDifyTaskProcessor().Process()
	postRunTask(&closure.isRunning, &closure.lastExecuteTimeInMs)
}

func (m *ProcessorPeriodScheduler) approachN8NTask(closure *ProcessorPeriodTaskClosure) {
	if !taskExecutionCheck(&closure.isRunning, closure.lastExecuteTimeInMs, closure.intervalInMs) {
		return
	}
	m.processorMgr.FetchApproachN8NTaskProcessor().Process()
	postRunTask(&closure.isRunning, &closure.lastExecuteTimeInMs)
}

func (m *ProcessorPeriodScheduler) recycleServiceLogFilesTask(closure *ProcessorPeriodTaskClosure) {
	if !taskExecutionCheck(&closure.isRunning, closure.lastExecuteTimeInMs, closure.intervalInMs) {
		return
	}
	m.recycleProcessor.FetchRecycleServiceLogFilesProcessor().RecycleLogFiles()
	postRunTask(&closure.isRunning, &closure.lastExecuteTimeInMs)
}

func (m *ProcessorPeriodScheduler) addRepeatingTask(
	taskType ProcessorPeriodTaskType, exec func(closure *ProcessorPeriodTaskClosure), intervalInMs int64) {
	if _, found := m.taskMap[taskType]; found {
		return
	}
	m.taskMap[taskType] = exec
	m.taskRunner.AddRepeatingTask(
		&ProcessorPeriodTaskClosure{
			scheduler:           m,
			taskType:            taskType,
			isRunning:           0,
			lastExecuteTimeInMs: 0,
			intervalInMs:        intervalInMs,
		}, intervalInMs)
}

func (m *ProcessorPeriodScheduler) Shutdown() {
	m.started = false
}

func taskExecutionCheck(isRunning *int32, lastExecuteTimeInMs int64, intervalInMs int64) bool {
	// avoid multi threads running
	// CompareAndSwapInt32: if var1 == var2, then var1 = var3, return true
	// else return false
	if atomic.CompareAndSwapInt32(isRunning, 1, 0) {
		return false
	}
	// check loop interval
	if timeutils.NowInMs() >= lastExecuteTimeInMs+intervalInMs {
		return true
	} else {
		atomic.StoreInt32(isRunning, 0)
		return false
	}
}

func postRunTask(isRunning *int32, lastExecuteTimeInMs *int64) {
	*lastExecuteTimeInMs = timeutils.NowInMs()
	atomic.StoreInt32(isRunning, 0)
}
