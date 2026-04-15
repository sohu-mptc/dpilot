package recycler

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/sohu-mptc/dpilot/server/pkg/utils/fileutils"
	"k8s.io/klog/v2"
)

// ServiceLogRecycler is a utility for recycling service log files based on a specified pattern and maximum count.
type ServiceLogRecycler struct {
	logDir   string
	pattern  string
	maxCount int
}

func NewServiceLogRecycler(logDir string, pattern string, maxCount int) *ServiceLogRecycler {
	return &ServiceLogRecycler{
		logDir:   logDir,
		pattern:  pattern,
		maxCount: maxCount,
	}
}

func (m *ServiceLogRecycler) RecycleLogFiles() {
	if !fileutils.CheckDirExists(m.logDir) {
		klog.Warningf("LogDirNotExists:%s Pattern:%s", m.logDir, m.pattern)
		return
	}
	var logFiles = make([]string, 0)
	{
		entries, err := os.ReadDir(m.logDir)
		if err != nil {
			klog.Warningf("ReadLogDirFailed LogDir:%s Error:%+v", m.logDir, err)
			return
		}
		for _, entry := range entries {
			info, err := entry.Info()
			if err != nil {
				klog.Warningf("GetFileInfoFailed Error:%+v", err)
				return
			}
			if info.IsDir() {
				continue
			}
			if !info.Mode().IsRegular() {
				continue
			}
			name := info.Name()
			if strings.Contains(name, m.pattern) {
				logFiles = append(logFiles, name)
			}
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(logFiles)))
	if len(logFiles) <= m.maxCount {
		klog.V(6).Infof("Pattern:%s MaxCount:%d size:%d", m.pattern, m.maxCount, len(logFiles))
		return
	}
	toDeleteFiles := logFiles[m.maxCount:]
	if toDeleteFiles == nil || len(toDeleteFiles) == 0 {
		klog.V(6).Infof("no toDeleteFiles")
		return
	}
	for _, fileName := range toDeleteFiles {
		path := fmt.Sprintf("%s/%s", m.logDir, fileName)
		_ = os.Remove(path)
	}
	klog.V(1).Infof(
		"LogFileRecycled:%d Pattern:%s MaxReserveCount:%d",
		len(toDeleteFiles), m.pattern, m.maxCount)
}
