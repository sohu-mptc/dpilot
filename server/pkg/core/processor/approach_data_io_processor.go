package processor

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/sohu-mptc/dpilot/server/cmd/dpilot/app/configuration"
	"github.com/sohu-mptc/dpilot/server/pkg/core/models"
	"github.com/sohu-mptc/dpilot/server/pkg/core/repo"
	"github.com/sohu-mptc/dpilot/server/pkg/core/repo/dify"
	"github.com/sohu-mptc/dpilot/server/pkg/core/repo/dpilot"
	"github.com/sohu-mptc/dpilot/server/pkg/core/repo/inter"
	"github.com/sohu-mptc/dpilot/server/pkg/core/repo/n8n"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/data"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/data/datamodel"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb"
	"k8s.io/klog/v2"
)

type ApproachDataIOProcessor struct {
	jobManager *repo.JobManager

	// Unified manager map: platform -> manager
	taskGroupManagers map[string]inter.TaskGroupManager

	srcDataIOMap     map[string]*data.SourceDataIO
	sinkDataIOMap    map[string]*data.SinkDataIO
	dpilotDB         *dpilotdb.DPilotDB
	groupLastIdCache map[string]int64

	lastCollectPendingDataCountMs     int64
	collectPendingDataCountIntervalMs int64
	config                            *configuration.EnvConfig

	// Progress tracking
	projectionProcessStat   map[string]*models.JobExecutionProgress // <projectionId>
	progressTracker         *ProgressTracker
	lastFlushProgressMs     int64
	flushProgressIntervalMs int64
	trackLock               sync.Mutex
}

func NewApproachDataIOProcessor(
	jobManager *repo.JobManager,
	dpilotTaskGroupMgr *dpilot.DPilotTaskGroupManager,
	difyTaskGroupMgr *dify.DifyTaskGroupManager,
	n8nTaskGroupMgr *n8n.N8NTaskGroupManager,
	dpilotDB *dpilotdb.DPilotDB,
	config *configuration.EnvConfig) *ApproachDataIOProcessor {

	taskGroupManagers := make(map[string]inter.TaskGroupManager)
	taskGroupManagers["dpilot"] = dpilotTaskGroupMgr
	taskGroupManagers["dify"] = difyTaskGroupMgr
	taskGroupManagers["n8n"] = n8nTaskGroupMgr

	return &ApproachDataIOProcessor{
		jobManager:        jobManager,
		taskGroupManagers: taskGroupManagers,

		srcDataIOMap:     make(map[string]*data.SourceDataIO),
		sinkDataIOMap:    make(map[string]*data.SinkDataIO),
		dpilotDB:         dpilotDB,
		groupLastIdCache: make(map[string]int64),
		config:           config,

		lastCollectPendingDataCountMs:     0,
		collectPendingDataCountIntervalMs: config.Variables.CollectMetricsProcessorIntervalInMs,

		// Initialize progress tracker with 5 second flush interval
		projectionProcessStat:   make(map[string]*models.JobExecutionProgress),
		progressTracker:         NewProgressTracker(dpilotDB, 5000),
		lastFlushProgressMs:     0,
		flushProgressIntervalMs: 5000,
	}
}

func (m *ApproachDataIOProcessor) Process() {
	m.syncJobs()
	m.processOutput()
	m.processInput()
	m.recycleTaskGroupTasks()
	m.updateProgressMetrics()

	nowMs := time.Now().UnixMilli()
	if nowMs-m.lastCollectPendingDataCountMs > m.collectPendingDataCountIntervalMs {
		m.lastCollectPendingDataCountMs = nowMs
	}

	// Flush progress to database periodically
	if nowMs-m.lastFlushProgressMs > m.flushProgressIntervalMs {
		m.lastFlushProgressMs = nowMs
		m.progressTracker.FlushToDatabase()
	}
}

func (m *ApproachDataIOProcessor) syncJobs() {
	allJobs, err := m.dpilotDB.QueryAllJobs()
	if err != nil {
		klog.ErrorS(err, "QueryAllJobsFailed")
		return
	}

	// Find jobs about to be removed, clean up their srcDataIO resources in advance (including temp tables)
	aliveJobIds := make(map[int]struct{})
	for _, job := range allJobs {
		aliveJobIds[job.GetId()] = struct{}{}
	}
	for _, jobId := range m.jobManager.GetAllJobIds() {
		if _, alive := aliveJobIds[jobId]; !alive {
			m.cleanupSourceDataIOByJobId(jobId)
		}
	}

	m.jobManager.UpdateFullJobs(allJobs)
}

func (m *ApproachDataIOProcessor) processOutput() {
	for platform, manager := range m.taskGroupManagers {
		m.processOutputForPlatform(platform, manager)
	}
}

func (m *ApproachDataIOProcessor) processOutputForPlatform(platform string, manager inter.TaskGroupManager) {
	groupIds := manager.GetAllGroupIdsV2()
	for groupId, jobId := range groupIds {
		// Safety check: confirm job still exists, avoid processing task groups from deleted jobs
		if job := m.jobManager.GetJob(jobId); job == nil {
			klog.V(2).InfoS("SkipProcessOutput:JobAlreadyDeleted", "JobId", jobId, "GroupId", groupId)
			continue
		}

		lastId := m.processOutputDataPerTaskGroup(jobId, groupId, manager)
		if lastId <= 0 {
			continue
		}

		// update lastId for jobId
		jobExecId := m.parseJobExecId(groupId)
		if err := m.dpilotDB.AddOrUpdateJobExecutionLastId(jobExecId, lastId); err == nil {
			klog.InfoS("UpdateJobExecutionLastIdDone", "Platform", platform, "JobExecId", jobExecId, "lastId", lastId)
		} else {
			klog.ErrorS(err, "UpdateJobExecutionLastIdFailed", "Platform", platform, "JobExecId", jobExecId)
		}
	}
}

func (m *ApproachDataIOProcessor) processOutputDataPerTaskGroup(
	jobId int,
	groupId string,
	manager inter.TaskGroupManager) int64 {

	taskGroup, found := manager.GetTaskGroup(groupId)
	if !found {
		klog.ErrorS(nil,
			"ApproachOutputDataProcessor:TaskGroupNotFound",
			"JobId", jobId, "GroupId", groupId)
		return -1
	}

	projectionId := m.parseProjectionIdKey(groupId)

	var lastTaskId int64 = -1
	outputCount := 0

	for {
		taskContext := taskGroup.SelectTaskToOutput()
		if taskContext == nil {
			break
		}

		outputs := taskContext.GetOutputs()
		klog.InfoS("ProcessOutputData",
			"JobId", jobId,
			"GroupId", groupId,
			"TaskId", taskContext.GetTaskId(),
			"Outputs", outputs)

		task := taskGroup.GetTask(taskContext.GetTaskId())
		if task == nil {
			continue
		}

		// Type assertion to access DataRecord
		var dataRecord *datamodel.DataRecord
		switch t := task.(type) {
		case *dpilot.DPilotTask:
			dataRecord = t.DataRecord
		case *dify.DifyTask:
			dataRecord = t.DataRecord
		case *n8n.N8NTask:
			dataRecord = t.DataRecord
		default:
			klog.ErrorS(nil, "UnknownTaskType", "TaskId", taskContext.GetTaskId())
			continue
		}

		if !m.isTaskEligibleForOutput(task) {
			klog.ErrorS(nil,
				"ApproachOutputDataProcessor:TaskNotEligibleForOutput",
				"JobId", jobId,
				"GroupId", groupId,
				"TaskId", taskContext.GetTaskId())
			continue
		}

		dataRecord.SetFieldValue(taskGroup.GetFieldName(), taskContext.GetOutputValue())
		taskGroup.InformTaskOutputDone(taskContext.GetTaskId(), nil)

		if !dataRecord.IsDone() {
			continue
		}

		// Sink data
		sinkOutput := dataRecord.GetOutput()
		dataIO := m.getSinkDataIO(jobId, m.parseProjectionId(groupId))
		if dataIO == nil {
			klog.ErrorS(nil,
				"ApproachOutputDataProcessor:SinkDataIONotAvailable",
				"JobId", jobId,
				"GroupId", groupId,
				"TaskId", taskContext.GetTaskId())
			continue
		}
		err := dataIO.AddOutputData(sinkOutput)
		if err != nil {
			m.addProjectionMetrics(projectionId, 0, 1)
			klog.ErrorS(err,
				"ApproachOutputDataProcessor:OutputDataFailed",
				"JobId", jobId,
				"GroupId", groupId,
				"TaskId", taskContext.GetTaskId(),
				"Outputs", sinkOutput)
		} else {
			outputCount++
			m.addProjectionMetrics(projectionId, 1, 0)
			klog.InfoS("ApproachOutputDataProcessor:OutputData",
				"JobId", jobId,
				"GroupId", groupId,
				"TaskId", taskContext.GetTaskId(),
				"Outputs", sinkOutput)
		}
		lastTaskId = taskContext.GetTaskId()
	}

	if outputCount > 0 {
		klog.InfoS("ProcessOutputDataPerTaskGroup:Success",
			"JobId", jobId,
			"GroupId", groupId,
			"OutputCount", outputCount,
			"LastTaskId", lastTaskId)
	}
	return lastTaskId
}

func (m *ApproachDataIOProcessor) isTaskEligibleForOutput(task interface{}) bool {
	switch t := task.(type) {
	case *dpilot.DPilotTask:
		return t.GetStage() == dpilot.DPilotTaskStageOutput
	case *dify.DifyTask:
		return t.GetStage() == dify.DifyTaskStageOutput
	case *n8n.N8NTask:
		return t.GetStage() == n8n.N8NTaskStageOutput
	default:
		return false
	}
}

func (m *ApproachDataIOProcessor) processInput() {
	jobIds := m.jobManager.GetAllJobIds()
	if len(jobIds) == 0 {
		return
	}
	for _, jobId := range jobIds {
		job := m.jobManager.GetJob(jobId)
		if job == nil {
			continue
		}
		for _, projection := range job.GetProjections() {
			m.processInputPerProjection(job, projection)
		}
	}
}

func (m *ApproachDataIOProcessor) processInputPerProjection(
	job *models.Job,
	projection *models.Projection) {
	jobId := job.GetId()

	// Check total task count limit
	totalTasks := m.getTotalProcessingTaskCount()
	if totalTasks >= int64(m.config.Variables.MaxConcurrentTotalTasks) {
		klog.V(1).InfoS("SkipAddTasks:TotalTasksLimitReached",
			"TotalTasks", totalTasks,
			"Limit", m.config.Variables.MaxConcurrentTotalTasks)
		return
	}

	// Check current job's task count limit
	jobTasks := m.getJobProcessingTaskCount(jobId)
	if jobTasks >= int64(m.config.Variables.MaxConcurrentJobTasks) {
		klog.V(1).InfoS("SkipAddTasks:JobTasksLimitReached",
			"JobId", jobId,
			"JobTasks", jobTasks,
			"Limit", m.config.Variables.MaxConcurrentJobTasks)
		return
	}

	// Get last ID from previous execution
	dataId := m.getDataId(job.GetId(), projection.Id)
	lastId, err := m.dpilotDB.GetJobExecutionLastId(dataId)
	if err != nil {
		klog.ErrorS(err, "GetJobExecutionLastId", "JobId", jobId, "DataId", dataId)
		return
	}

	// Use cached lastId (if larger)
	if cachedLastId := m.getCachedLastExecGroupId(dataId); cachedLastId > lastId {
		lastId = cachedLastId
	}

	// Read data from datasource
	dataIO := m.getSourceDataIO(job.GetId(), projection.Id)
	if dataIO == nil {
		klog.ErrorS(nil, "GetSourceDataIOFailed", "JobId", jobId)
		return
	}
	var needCount = int64(m.config.Variables.MaxConcurrentJobTasks)
	inputDatas, err := dataIO.GetInputDatas(lastId, needCount)
	if err != nil {
		klog.ErrorS(err, "GetInputDatasFailed", "JobId", jobId, "DataId", dataId, "LastId", lastId)
		return
	}

	// If no new data, return directly
	if len(inputDatas) == 0 {
		return
	}

	// Add data to TaskGroup
	var newTaskId int64 = -1
	addedCount := 0
	for _, inputData := range inputDatas {
		dataRecord := datamodel.NewDataRecord(projection.Projection, inputData.Data)
		addedCount++
		if newTaskId < inputData.Id {
			newTaskId = inputData.Id
		}

		// If no workflow functions, write directly to sink
		if len(projection.WfFunctions) == 0 {
			sinkOutput := dataRecord.GetOutput()
			dataIO := m.getSinkDataIO(jobId, projection.Id)
			if dataIO == nil {
				klog.ErrorS(nil,
					"ApproachInputDataProcessor:SinkDataIONotAvailable",
					"JobId", jobId,
					"ProjectionId", projection.Id,
					"InputDataId", inputData.Id)
				continue
			}
			projectionId := m.getProjectionIdKey(jobId, projection.Id)
			err := dataIO.AddOutputData(sinkOutput)
			if err != nil {
				m.addProjectionMetrics(projectionId, 0, 1)
				klog.ErrorS(err,
					"ApproachInputDataProcessor:DirectOutputDataFailed",
					"JobId", jobId,
					"ProjectionId", projection.Id,
					"InputDataId", inputData.Id,
					"Outputs", sinkOutput)
			} else {
				m.addProjectionMetrics(projectionId, 1, 0)
				klog.InfoS("ApproachInputDataProcessor:DirectOutputData",
					"JobId", jobId,
					"ProjectionId", projection.Id,
					"InputDataId", inputData.Id,
					"Outputs", sinkOutput)
			}
			continue
		}

		// Each function in projection corresponds to a taskGroup
		for _, wfFunc := range projection.WfFunctions {
			groupId := m.getTaskGroupId(jobId, projection.Id, wfFunc.FuncName, wfFunc.SinkField)

			// Find corresponding appId and apiKey from job.WorkflowFunctions
			var appId, apiKey string
			for _, workflowFunc := range job.WorkflowFunctions {
				if workflowFunc.Name == wfFunc.FuncName {
					appId = workflowFunc.AppID
					apiKey = workflowFunc.GetApiKey()
					break
				}
			}

			if appId == "" {
				klog.ErrorS(nil, "WorkflowFunctionNotFound", "JobId", jobId, "FuncName", wfFunc.FuncName)
				continue
			}

			// Get manager for platform
			manager, exists := m.taskGroupManagers[wfFunc.Platform]
			if !exists {
				klog.ErrorS(nil, "TaskGroupManagerNotFound", "Platform", wfFunc.Platform)
				continue
			}

			// Get or create task group
			taskGroup := manager.GetOrCreateTaskGroup(jobId, groupId, appId, apiKey, wfFunc.SinkField)
			if taskGroup == nil {
				klog.ErrorS(nil, "GetOrCreateTaskGroupFailed",
					"Platform", wfFunc.Platform,
					"JobId", jobId,
					"GroupId", groupId)
				return
			}
			taskGroup.AddTask(inputData.Id, dataRecord)
		}
	}

	// Update cached lastId, prevent reading same data again in next loop
	if newTaskId > 0 {
		m.updateCachedLastExecGroupId(dataId, newTaskId)
		klog.InfoS("UpdateCachedLastId",
			"JobId", jobId,
			"DataId", dataId,
			"NewLastId", newTaskId,
			"AddedCount", addedCount)
	}
}

func (m *ApproachDataIOProcessor) recycleTaskGroupTasks() {
	for platform, manager := range m.taskGroupManagers {
		groupIds := manager.GetAllGroupIds()
		for _, groupId := range groupIds {
			taskGroup, found := manager.GetTaskGroup(groupId)
			if !found {
				continue
			}
			failedCount := taskGroup.GetFailedTaskCount()
			if failedCount > 0 {
				m.addProjectionMetrics(m.parseProjectionIdKey(groupId), 0, int(failedCount))
			}
			taskGroup.RecycleObsoleteTasks()
			klog.V(4).InfoS("RecycleTaskGroupTasks", "Platform", platform, "GroupId", groupId)
		}
	}
}

// common tools
func (m *ApproachDataIOProcessor) getCachedLastExecGroupId(groupId string) int64 {
	if lastId, exists := m.groupLastIdCache[groupId]; exists {
		return lastId
	}
	return -1
}

func (m *ApproachDataIOProcessor) updateCachedLastExecGroupId(groupId string, lastId int64) {
	m.groupLastIdCache[groupId] = lastId
}

func (m *ApproachDataIOProcessor) getTaskGroupId(jobId int, projectionId int, funcName string, fieldName string) string {
	return fmt.Sprintf("%d_%d_%s_%s", jobId, projectionId, funcName, fieldName)
}

func (m *ApproachDataIOProcessor) getDataId(jobId int, projectionId int) string {
	return fmt.Sprintf("%d_%d", jobId, projectionId)
}

// cleanupSourceDataIOByJobId - Clean up all source DataIO resources for specified job (including temp tables)
// Also clean up cache in sinkDataIOMap, groupLastIdCache, progressTracker, projectionProcessStat and taskGroups belonging to this job
func (m *ApproachDataIOProcessor) cleanupSourceDataIOByJobId(jobId int) {
	prefix := fmt.Sprintf("%d_", jobId)

	// Clean up srcDataIOMap
	for key, dataIO := range m.srcDataIOMap {
		if strings.HasPrefix(key, prefix) {
			if err := dataIO.Cleanup(); err != nil {
				klog.ErrorS(err, "CleanupSourceDataIOFailed", "JobId", jobId, "Key", key)
			} else {
				klog.InfoS("CleanupSourceDataIODone", "JobId", jobId, "Key", key)
			}
			delete(m.srcDataIOMap, key)
		}
	}

	// Clean up sinkDataIOMap
	for key := range m.sinkDataIOMap {
		if strings.HasPrefix(key, prefix) {
			delete(m.sinkDataIOMap, key)
		}
	}

	// Clean up groupLastIdCache
	for key := range m.groupLastIdCache {
		if strings.HasPrefix(key, prefix) {
			delete(m.groupLastIdCache, key)
		}
	}

	// Clean up projectionProcessStat
	m.trackLock.Lock()
	for key := range m.projectionProcessStat {
		if strings.HasPrefix(key, prefix) {
			delete(m.projectionProcessStat, key)
		}
	}
	m.trackLock.Unlock()

	// Clean up progressTracker cache
	m.progressTracker.Clear(jobId)

	// Clean up task groups for all platforms
	for platform, manager := range m.taskGroupManagers {
		manager.RemoveTaskGroupsByJobId(jobId)
		klog.InfoS("TaskGroupsCleanedForJob", "JobId", jobId, "Platform", platform)
	}
}

func (m *ApproachDataIOProcessor) parseJobExecId(groupId string) string {
	parts := strings.Split(groupId, "_")
	if len(parts) < 2 {
		klog.ErrorS(nil, "InvalidGroupId", "GroupId", groupId)
		return groupId
	}
	// Remove funcName, replace with recordId
	return fmt.Sprintf("%s_%s", parts[0], parts[1])
}

func (m *ApproachDataIOProcessor) parseProjectionId(groupId string) int {
	// AI implementation: refer to getTaskGroupId function implementation, parse projectionId from it
	parts := strings.Split(groupId, "_")
	if len(parts) < 2 {
		klog.ErrorS(nil, "InvalidGroupId", "GroupId", groupId)
		return -1
	}
	// groupId format: {jobId}_{projectionId}_{funcName}_{fieldName}
	// Parse projectionId (index 1)
	var projectionId int
	_, err := fmt.Sscanf(parts[1], "%d", &projectionId)
	if err != nil {
		klog.ErrorS(err, "ParseProjectionIdFailed", "GroupId", groupId, "Part", parts[1])
		return -1
	}
	return projectionId
}

func (m *ApproachDataIOProcessor) getSourceDataIO(jobId int, projectionId int) *data.SourceDataIO {
	job := m.jobManager.GetJob(jobId)
	if job == nil {
		klog.ErrorS(nil, "JobNotExists", "JobId", jobId)
		return nil
	}

	if job.Source == nil {
		klog.ErrorS(nil, "SourceNotConfigured", "JobId", jobId)
		return nil
	}

	dataIOKey := fmt.Sprintf("%d_%d_%s_%s", jobId, projectionId, job.Source.Type, job.Source.Ip)
	if dataIO, exists := m.srcDataIOMap[dataIOKey]; exists {
		return dataIO
	}

	// create dataIO
	var dataOpt data.SourceDataOperator
	if job.Source.Type == "mysql" {
		dataOpt = data.NewMysqlSourceOperator(job.Source, job.Transforms[projectionId])
	} else if job.Source.Type == "postgres" {
		dataOpt = data.NewPostgresSourceOperator(job.Source, job.Transforms[projectionId])
	} else if job.Source.Type == "doris" {
		dataOpt = data.NewDorisSourceOperator(job.Source, job.Transforms[projectionId])
	} else {
		klog.ErrorS(nil, "Unsupported source type", "JobId", jobId, "Type", job.Source.Type)
		return nil
	}

	dataIO := data.NewSourceDataIO(dataOpt)
	m.srcDataIOMap[dataIOKey] = dataIO
	klog.InfoS("ApproachDataIOProcessor:SourceDataIOCreated", "JobId", jobId, "ProjectionId", projectionId, "Type", job.Source.Type)
	return dataIO
}

func (m *ApproachDataIOProcessor) getSinkDataIO(jobId int, projectionId int) *data.SinkDataIO {
	job := m.jobManager.GetJob(jobId)
	if job == nil {
		klog.ErrorS(nil, "JobNotExists", "JobId", jobId)
		return nil
	}

	// Fix: use job.Sink instead of job.Source
	if job.Sink == nil {
		klog.ErrorS(nil, "SinkNotConfigured", "JobId", jobId)
		return nil
	}

	dataIOKey := fmt.Sprintf("%d_%d_%s_%s", jobId, projectionId, job.Sink.Type, job.Sink.Ip)
	if dataIO, exists := m.sinkDataIOMap[dataIOKey]; exists {
		return dataIO
	}

	// create dataIO
	var dataOpt data.SinkDataOperator
	if job.Sink.Type == "mysql" {
		dataOpt = data.NewMysqlSinkOperator(job.Sink, job.Transforms[projectionId].SinkTable)
	} else if job.Sink.Type == "postgres" {
		dataOpt = data.NewPostgresSinkOperator(job.Sink, job.Transforms[projectionId].SinkTable)
	} else if job.Sink.Type == "doris" {
		dataOpt = data.NewDorisSinkOperator(job.Sink, job.Transforms[projectionId].SinkTable)
	} else {
		klog.ErrorS(nil, "Unsupported sink type", "JobId", jobId, "Type", job.Sink.Type)
		return nil
	}

	dataIO := data.NewSinkDataIO(dataOpt)
	m.sinkDataIOMap[dataIOKey] = dataIO
	klog.InfoS("ApproachDataIOProcessor:SinkDataIOCreated", "JobId", jobId, "ProjectionId", projectionId, "Type", job.Sink.Type, "SinkTable", job.Transforms[projectionId].SinkTable)
	return dataIO
}

// updateProgressMetrics updates progress metrics for all running jobs
func (m *ApproachDataIOProcessor) updateProgressMetrics() {
	jobIds := m.jobManager.GetAllJobIds()
	if len(jobIds) == 0 {
		return
	}

	for _, jobId := range jobIds {
		job := m.jobManager.GetJob(jobId)
		if job == nil {
			continue
		}

		for _, projection := range job.GetProjections() {
			m.updateProgressMetricsForProjection(job, projection)
		}
	}
}

// updateProgressMetricsForProjection updates progress metrics for a specific projection
func (m *ApproachDataIOProcessor) updateProgressMetricsForProjection(job *models.Job, projection *models.Projection) {
	jobId := job.GetId()
	projectionId := projection.Id

	// Get source table total rows
	totalRows := m.getSourceTableTotalRows(jobId, projection)

	// Get last processed ID
	dataId := m.getDataId(jobId, projectionId)
	lastId, err := m.dpilotDB.GetJobExecutionLastId(dataId)
	if err != nil {
		klog.ErrorS(err, "GetJobExecutionLastId failed", "JobId", jobId, "DataId", dataId)
		return
	}

	// Use cached lastId if it's larger
	if cachedLastId := m.getCachedLastExecGroupId(dataId); cachedLastId > lastId {
		lastId = cachedLastId
	}

	// Calculate pending rows
	pendingRows := totalRows - lastId
	if pendingRows < 0 {
		pendingRows = 0
	}

	// Get task statistics from all task groups for this projection
	processingRows := m.getProcessingRowsCount(jobId, projection)

	// Get success and failed rows from projectionProcessStat
	projectionIdKey := m.getProjectionIdKey(jobId, projection.Id)
	var successRows, failedRows int64 = 0, 0
	m.trackLock.Lock()
	if stat, exists := m.projectionProcessStat[projectionIdKey]; exists {
		successRows = stat.SuccessRows
		failedRows = stat.FailedRows
	}
	m.trackLock.Unlock()
	completedRows := successRows + failedRows

	// Create progress object
	progress := &models.JobExecutionProgress{
		JobId:          jobId,
		ProjectionId:   projectionId,
		TotalRows:      totalRows,
		PendingRows:    pendingRows,
		LoadingRows:    0,
		ProcessingRows: processingRows,
		CompletedRows:  completedRows,
		SuccessRows:    successRows,
		FailedRows:     failedRows,
	}

	// Update progress tracker
	m.progressTracker.UpdateProgress(jobId, projectionId, progress)

	klog.V(4).InfoS("UpdateProgressMetrics",
		"JobId", jobId,
		"ProjectionId", projectionId,
		"TotalRows", totalRows,
		"PendingRows", pendingRows,
		"ProcessingRows", processingRows,
		"CompletedRows", completedRows,
		"SuccessRows", successRows,
		"FailedRows", failedRows)
}

// getSourceTableTotalRows gets the total row count from source table
func (m *ApproachDataIOProcessor) getSourceTableTotalRows(jobId int, projection *models.Projection) int64 {
	job := m.jobManager.GetJob(jobId)
	if job == nil || job.Source == nil {
		return 0
	}

	// Get the source data IO to query total row count
	dataIO := m.getSourceDataIO(jobId, projection.Id)
	if dataIO == nil {
		klog.ErrorS(nil, "GetSourceDataIOFailed", "JobId", jobId)
		return 0
	}

	// Get the operator from the data IO
	operator := dataIO.GetOperator()
	if operator == nil {
		klog.ErrorS(nil, "SourceDataOperatorNotAvailable", "JobId", jobId)
		return 0
	}

	// Query total row count
	totalRows, err := operator.GetTotalRowCount()
	if err != nil {
		klog.ErrorS(err, "GetTotalRowCountFailed", "JobId", jobId)
		return 0
	}

	return totalRows
}

// getProcessingRowsCount counts tasks in processing state (Wait, Run)
func (m *ApproachDataIOProcessor) getProcessingRowsCount(jobId int, projection *models.Projection) int64 {
	var count int64 = 0
	for _, manager := range m.taskGroupManagers {
		groupIds := manager.GetAllGroupIds()
		for _, groupId := range groupIds {
			// Check if this group belongs to this job and projection
			if !m.belongsToJobProjection(groupId, jobId, projection.Id) {
				continue
			}

			taskGroup, found := manager.GetTaskGroup(groupId)
			if !found {
				continue
			}
			count += taskGroup.GetProcessingTaskCount()
		}
	}
	return count
}

// belongsToJobProjection checks if a group ID belongs to a specific job and projection
func (m *ApproachDataIOProcessor) belongsToJobProjection(groupId string, jobId int, projectionId int) bool {
	// groupId format: {jobId}_{projectionId}_{funcName}_{fieldName}
	parts := strings.Split(groupId, "_")
	if len(parts) < 2 {
		return false
	}

	var gJobId, gProjectionId int
	_, err := fmt.Sscanf(parts[0], "%d", &gJobId)
	if err != nil {
		return false
	}
	_, err = fmt.Sscanf(parts[1], "%d", &gProjectionId)
	if err != nil {
		return false
	}

	return gJobId == jobId && gProjectionId == projectionId
}

func (m *ApproachDataIOProcessor) addProjectionMetrics(projectionId string, successCount int, failureCount int) {
	// 1. Get JobExecutionProgress for jobId from projectionProcessStat, create if not exists
	m.trackLock.Lock()
	defer m.trackLock.Unlock()
	progress, exists := m.projectionProcessStat[projectionId]
	if !exists {
		progress = &models.JobExecutionProgress{}
		m.projectionProcessStat[projectionId] = progress
	}

	// 2. Add successCount and failureCount to corresponding fields
	progress.SuccessRows += int64(successCount)
	progress.FailedRows += int64(failureCount)
}

func (m *ApproachDataIOProcessor) getProjectionIdKey(jobId int, projectionId int) string {
	return fmt.Sprintf("%d_%d", jobId, projectionId)
}

func (m *ApproachDataIOProcessor) parseProjectionIdKey(groupId string) string {
	// Based on groupId format, parse correct projectionId from groupId
	// groupId format: {jobId}_{projectionId}_{funcName}_{fieldName}
	// Return format: {jobId}_{projectionId}
	parts := strings.Split(groupId, "_")
	if len(parts) < 2 {
		klog.ErrorS(nil, "InvalidGroupId", "GroupId", groupId)
		return ""
	}
	return fmt.Sprintf("%s_%s", parts[0], parts[1])
}

// getJobProcessingTaskCount Count all processing tasks for specified job
func (m *ApproachDataIOProcessor) getJobProcessingTaskCount(jobId int) int64 {
	var count int64 = 0
	for _, manager := range m.taskGroupManagers {
		groupIds := manager.GetAllGroupIdsV2()
		for groupId, gJobId := range groupIds {
			if gJobId != jobId {
				continue
			}
			if taskGroup, found := manager.GetTaskGroup(groupId); found {
				count += taskGroup.GetProcessingTaskCount()
			}
		}
	}
	return count
}

// getTotalProcessingTaskCount Count all processing tasks
func (m *ApproachDataIOProcessor) getTotalProcessingTaskCount() int64 {
	var count int64 = 0
	for _, manager := range m.taskGroupManagers {
		groupIds := manager.GetAllGroupIds()
		for _, groupId := range groupIds {
			if taskGroup, found := manager.GetTaskGroup(groupId); found {
				count += taskGroup.GetProcessingTaskCount()
			}
		}
	}
	return count
}