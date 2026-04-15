package recycle

import "github.com/sohu-mptc/dpilot/server/pkg/common/recycler"

type RecycleServiceLogFilesProcessor struct {
	logDir   string
	maxCount int
	patterns []string
}

func NewRecycleServiceLogFilesProcessor(logDir string, maxCount int) *RecycleServiceLogFilesProcessor {
	return &RecycleServiceLogFilesProcessor{
		logDir:   logDir,
		maxCount: maxCount,
		patterns: []string{"INFO", "WARNING", "ERROR", "FATAL"},
	}
}

func (m *RecycleServiceLogFilesProcessor) RecycleLogFiles() {
	for _, pattern := range m.patterns {
		logRecycler := recycler.NewServiceLogRecycler(m.logDir, pattern, m.maxCount)
		logRecycler.RecycleLogFiles()
	}
}
