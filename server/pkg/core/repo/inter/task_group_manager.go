package inter

type TaskGroupManager interface {
	GetOrCreateTaskGroup(jobId int, groupId, appId, apiKey, fieldName string) TaskGroup
	GetTaskGroup(groupId string) (TaskGroup, bool)
	GetAllGroupIdsV2() map[string]int
	GetAllGroupIds() []string
	RemoveTaskGroupsByJobId(jobId int)
}
