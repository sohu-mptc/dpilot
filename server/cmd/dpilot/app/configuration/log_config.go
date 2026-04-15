package configuration

import (
	"flag"
	"os"
	"path/filepath"
	"strings"

	"github.com/sohu-mptc/dpilot/server/pkg/utils/configutils"

	"github.com/spf13/viper"
)

const (
	DefaultLogConfigFilePath = "log_conf.json"
	LogConfigArgName         = "--log_config"
)

type LogConfig struct {
	LogFile         string
	LogBacktraceAt  string
	LogFileMaxSize  uint64
	Verbose         int
	AddDirHeader    bool
	AlsoLogToStderr bool
	LogToStderr     bool
	SkipHeaders     bool
	SkipLogHeaders  bool
}

func LoadLogConfig(defaultLogFile string) {
	logConfFilePath := parseLogConfFilePath(defaultLogFile)

	v := viper.New()
	configutils.LoadConfig(v, logConfFilePath, "")
	fs := flag.CommandLine
	for _, key := range v.AllKeys() {
		f := fs.Lookup(key)
		if f == nil {
			fs.Set(key, v.GetString(key))
		} else {
			f.Value.Set(v.GetString(key))
		}
	}
}

func parseLogConfFilePath(defaultLogFile string) string {
	// 1. 优先从环境变量读取
	if envPath := os.Getenv("LOG_CONFIG_PATH"); envPath != "" {
		if _, err := os.Stat(envPath); err == nil {
			return envPath
		}
		panic("LogConfigFilePath from env does not exist: " + envPath)
	}

	// 2. 其次从命令行参数读取（保持向后兼容）
	if len(os.Args) > 0 {
		for _, value := range os.Args {
			if !strings.HasPrefix(value, LogConfigArgName) {
				continue
			}
			items := strings.Split(value, "=")
			if len(items) != 2 {
				continue
			}
			if strings.Trim(items[0], " ") != LogConfigArgName {
				continue
			}
			logConfFilePath := strings.Trim(items[1], " ")
			if _, err := os.Stat(logConfFilePath); err == nil {
				return logConfFilePath
			}
			panic("LogConfigFilePath from args does not exist: " + logConfFilePath)
		}
	}

	// 3. 尝试当前工作目录
	if _, err := os.Stat(DefaultLogConfigFilePath); err == nil {
		return DefaultLogConfigFilePath
	}

	// 4. 尝试相对于可执行文件所在目录
	exePath, err := os.Executable()
	if err == nil {
		exeDir := filepath.Dir(exePath)
		relPath := filepath.Join(exeDir, "conf", DefaultLogConfigFilePath)
		if _, err := os.Stat(relPath); err == nil {
			return relPath
		}
	}

	if _, err := os.Stat(defaultLogFile); err == nil {
		return defaultLogFile
	}

	panic("LogConfigFilePath does not exist: " + DefaultLogConfigFilePath)
}