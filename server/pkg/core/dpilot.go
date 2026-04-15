package core

import (
	"syscall"

	"github.com/sohu-mptc/dpilot/server/cmd/dpilot/app/configuration"
	"github.com/sohu-mptc/dpilot/server/pkg/core/httpserver"
	"github.com/sohu-mptc/dpilot/server/pkg/core/processor"
	"github.com/sohu-mptc/dpilot/server/pkg/core/recycle"
	"github.com/sohu-mptc/dpilot/server/pkg/core/scheduler"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb"
)

type DPilot struct {
	processorMgr     *processor.DPilotProcessorManager
	recycleProcessor *recycle.RecycleProcessorManager
	periodScheduler  *scheduler.ProcessorPeriodScheduler
	httpServer       *httpserver.DPilotHttpServer
	// stop channel
	StopCh <-chan struct{}
}

func NewDPilot(config *configuration.EnvConfig) (*DPilot, error) {
	dpilotDB := dpilotdb.NewDPilotDB(config)
	difyDB := dpilotdb.GetDifyInstance(dpilotDB)

	processorMgr := processor.NewDPilotProcessorManager(config, dpilotDB)
	recycleProcessorMgr := recycle.NewRecycleProcessorManager(config, dpilotDB)
	return &DPilot{
		processorMgr:     processorMgr,
		recycleProcessor: recycleProcessorMgr,
		periodScheduler:  scheduler.NewProcessorPeriodScheduler(processorMgr, recycleProcessorMgr, config.Variables),
		httpServer:       httpserver.NewDPilotHttpServer(config.Variables.HttpPort, dpilotDB, difyDB, config),
	}, nil
}

func (m *DPilot) Run(stopCh <-chan struct{}) error {
	syscall.Umask(0)
	m.periodScheduler.Start()

	m.httpServer.Start()

	// halt & receive SIGTERM signals
	<-stopCh
	return nil
}
