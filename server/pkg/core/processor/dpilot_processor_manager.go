package processor

import (
	"github.com/sohu-mptc/dpilot/server/cmd/dpilot/app/configuration"
	"github.com/sohu-mptc/dpilot/server/pkg/core/repo"
	"github.com/sohu-mptc/dpilot/server/pkg/core/repo/dify"
	"github.com/sohu-mptc/dpilot/server/pkg/core/repo/dpilot"
	"github.com/sohu-mptc/dpilot/server/pkg/core/repo/n8n"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb"
	difyengine "github.com/sohu-mptc/dpilot/server/pkg/platform/dify"
	n8nengine "github.com/sohu-mptc/dpilot/server/pkg/platform/n8n"
)

type DPilotProcessorManager struct {
	approachDataIOProcessor   *ApproachDataIOProcessor
	approachNodeRunProcessor  *ApproachNodeRunProcessor
	approachDifyTaskProcessor *ApproachDifyTaskProcessor
	approachN8NTaskProcessor  *ApproachN8NTaskProcessor
}

func NewDPilotProcessorManager(config *configuration.EnvConfig, dpilotDB *dpilotdb.DPilotDB) *DPilotProcessorManager {
	jobManager := repo.NewJobManager(dpilotDB)
	dpilotTaskGroupMgr := dpilot.NewDPilotTaskGroupManager(dpilotDB, config)
	difyTaskGroupMgr := dify.NewDifyTaskGroupManager(dpilotDB, config)
	difyTaskEngine := difyengine.NewDifyEngine("dify-task-engine", config.Variables.DifyTaskEngineMaxConcurrentCount)
	difyTaskEngine.Start()
	n8nTaskGroupMgr := n8n.NewN8NTaskGroupManager()
	n8nTaskEngine := n8nengine.NewN8NEngine("n8n-task-engine", config.Variables.N8NTaskEngineMaxConcurrentCount)
	n8nTaskEngine.Start()
	processorManager := &DPilotProcessorManager{
		approachDataIOProcessor:   NewApproachDataIOProcessor(jobManager, dpilotTaskGroupMgr, difyTaskGroupMgr, n8nTaskGroupMgr, dpilotDB, config),
		approachNodeRunProcessor:  NewApproachNodeRunProcessor(dpilotTaskGroupMgr, config.Variables),
		approachDifyTaskProcessor: NewApproachDifyTaskProcessor(difyTaskGroupMgr, difyTaskEngine, dpilotDB),
		approachN8NTaskProcessor:  NewApproachN8NTaskProcessor(n8nTaskGroupMgr, n8nTaskEngine, dpilotDB),
	}
	return processorManager
}

func (m *DPilotProcessorManager) FetchApproachDataIOProcessor() *ApproachDataIOProcessor {
	return m.approachDataIOProcessor
}

func (m *DPilotProcessorManager) FetchApproachNodeRunProcessor() *ApproachNodeRunProcessor {
	return m.approachNodeRunProcessor
}

func (m *DPilotProcessorManager) FetchApproachDifyTaskProcessor() *ApproachDifyTaskProcessor {
	return m.approachDifyTaskProcessor
}

func (m *DPilotProcessorManager) FetchApproachN8NTaskProcessor() *ApproachN8NTaskProcessor {
	return m.approachN8NTaskProcessor
}
