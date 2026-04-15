package dpilot

import "testing"

func TestDPilotTaskGroup_SelectTaskToOutput_IgnoresFailedTask(t *testing.T) {
	group := &DPilotTaskGroup{
		groupId:   "job_0_func_result",
		appId:     "app-1",
		fieldName: "result",
		taskMap: map[int64]*DPilotTask{
			1: {
				TaskId: 1,
				stage:  DPilotTaskStageFailed,
			},
		},
	}

	got := group.SelectTaskToOutput()
	if got != nil {
		t.Fatalf("failed task should not be selected for output")
	}
}

func TestDPilotTaskGroup_SelectTaskToOutput_ReturnsReadyTask(t *testing.T) {
	group := &DPilotTaskGroup{
		groupId:   "job_0_func_result",
		appId:     "app-1",
		fieldName: "result",
		taskMap: map[int64]*DPilotTask{
			2: {
				TaskId:  2,
				stage:   DPilotTaskStageReady,
				outputs: map[string]interface{}{"result": "ok"},
			},
		},
	}

	got := group.SelectTaskToOutput()
	if got == nil {
		t.Fatalf("ready task should be selected for output")
	}
	if got.GetTaskId() != 2 {
		t.Fatalf("task id = %d, want 2", got.GetTaskId())
	}

	task := group.taskMap[2]
	if task.GetStage() != DPilotTaskStageOutput {
		t.Fatalf("task stage = %s, want Output", task.GetStage().String())
	}
}

func TestDPilotTaskGroup_InformTaskOutputDone_OnlyTransitionsFromOutput(t *testing.T) {
	group := &DPilotTaskGroup{
		groupId:   "job_0_func_result",
		appId:     "app-1",
		fieldName: "result",
		taskMap: map[int64]*DPilotTask{
			1: {
				TaskId: 1,
				stage:  DPilotTaskStageFailed,
			},
			2: {
				TaskId: 2,
				stage:  DPilotTaskStageOutput,
			},
		},
	}

	group.InformTaskOutputDone(1, nil)
	if got := group.taskMap[1].GetStage(); got != DPilotTaskStageFailed {
		t.Fatalf("failed task stage = %s, want Failed", got.String())
	}

	group.InformTaskOutputDone(2, nil)
	if got := group.taskMap[2].GetStage(); got != DPilotTaskStageDone {
		t.Fatalf("output task stage = %s, want Done", got.String())
	}
}

func TestDPilotTaskGroup_RecycleObsoleteTasks_RemovesFailedAndDone(t *testing.T) {
	group := &DPilotTaskGroup{
		groupId:   "job_0_func_result",
		appId:     "app-1",
		fieldName: "result",
		taskMap: map[int64]*DPilotTask{
			1: {
				TaskId: 1,
				stage:  DPilotTaskStageDone,
			},
			2: {
				TaskId: 2,
				stage:  DPilotTaskStageFailed,
			},
			3: {
				TaskId: 3,
				stage:  DPilotTaskStageWait,
			},
		},
	}

	group.RecycleObsoleteTasks()

	if _, exists := group.taskMap[1]; exists {
		t.Fatalf("done task should be recycled")
	}
	if _, exists := group.taskMap[2]; exists {
		t.Fatalf("failed task should be recycled")
	}
	if _, exists := group.taskMap[3]; !exists {
		t.Fatalf("wait task should be kept")
	}
}
