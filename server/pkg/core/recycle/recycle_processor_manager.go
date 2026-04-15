package recycle

import (
	"path"

	"github.com/sohu-mptc/dpilot/server/cmd/dpilot/app/configuration"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb"
)

type RecycleProcessorManager struct {
	recycleServiceLogFilesProcessor *RecycleServiceLogFilesProcessor
}

func NewRecycleProcessorManager(config *configuration.EnvConfig, dpilotDB *dpilotdb.DPilotDB) *RecycleProcessorManager {
	logDirPath := path.Join(config.Variables.WorkRoot, config.Variables.LogDir)
	processorManager := &RecycleProcessorManager{
		recycleServiceLogFilesProcessor: NewRecycleServiceLogFilesProcessor(logDirPath, config.Variables.MaxLogFileReserveCount),
	}
	return processorManager
}

func (m *RecycleProcessorManager) FetchRecycleServiceLogFilesProcessor() *RecycleServiceLogFilesProcessor {
	return m.recycleServiceLogFilesProcessor
}
