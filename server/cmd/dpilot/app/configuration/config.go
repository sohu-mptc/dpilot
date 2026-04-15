package configuration

import (
	"encoding/json"
	"os"
	"strings"
	"sync"

	"github.com/spf13/pflag"
	"k8s.io/klog/v2"
)

const (
	DefaultMaxConnectTimeout = 60
)

type Config struct {
	// WorkRoot is the root directory for the application
	WorkRoot string

	// port
	HttpPort int32

	// processor config
	ApproachDataIOProcessorIntervalInMs      int64
	ApproachNodeRunProcessorIntervalInMs     int64
	CollectMetricsProcessorIntervalInMs      int64
	ApproachJobPriorityProcessorIntervalInMs int64
	RecycleDatabaseProcessorIntervalInMs     int64

	// log config
	LogDir                      string
	MaxLogFileReserveCount      int
	RecycleLogFilesIntervalInMs int64

	// reserved days for logs
	MinProdReservedDays int
	MinDevReservedDays  int

	// node engine max concurrent count
	StartNodeEngineMaxConcurrentCount              int
	EndNodeEngineMaxConcurrentCount                int
	CodeNodeEngineMaxConcurrentCount               int
	LlmNodeEngineMaxConcurrentCount                int
	HttpRequestNodeEngineMaxConcurrentCount        int
	IfElseNodeEngineMaxConcurrentCount             int
	VariableAggregatorNodeEngineMaxConcurrentCount int
	IterationNodeEngineMaxConcurrentCount          int
	IterationStartNodeEngineMaxConcurrentCount     int
	ToolNodeEngineMaxConcurrentCount               int
	ListOperatorNodeEngineMaxConcurrentCount       int
	DifyTaskEngineMaxConcurrentCount               int
	N8NTaskEngineMaxConcurrentCount                int

	// job priority
	JobPriority string

	// llm limiter map
	LlmLimiterMap string

	// Dify storage path
	DifyStoragePath string

	// Max concurrent tasks per job
	MaxConcurrentJobTasks int

	// Max concurrent total tasks across all jobs
	MaxConcurrentTotalTasks int
}

var once sync.Once

func LoadFlags() *Config {
	var instance *Config
	once.Do(func() {
		pwd, _ := os.Getwd()
		instance = &Config{}
		fs := pflag.NewFlagSet("", pflag.ExitOnError)
		fs.StringVar(&instance.WorkRoot, "work_root_path", pwd, "")
		fs.Int32Var(&instance.HttpPort, "http_port", 10030, "")
		fs.Int64Var(&instance.ApproachDataIOProcessorIntervalInMs, "approach_data_io_processor_interval_in_ms", 1000, "")
		fs.Int64Var(&instance.ApproachNodeRunProcessorIntervalInMs, "approach_node_run_processor_interval_in_ms", 100, "")
		fs.Int64Var(&instance.CollectMetricsProcessorIntervalInMs, "collect_metrics_processor_interval_in_ms", 10000, "")
		fs.Int64Var(&instance.ApproachJobPriorityProcessorIntervalInMs, "approach_job_priority_processor_interval_in_ms", 10000, "")
		fs.StringVar(&instance.LogDir, "log_dir", "log", "")
		fs.IntVar(&instance.MaxLogFileReserveCount, "max_log_file_reserve_count", 10, "")
		fs.Int64Var(&instance.RecycleLogFilesIntervalInMs, "recycle_log_files_interval_in_ms", 600*1000, "")
		fs.Int64Var(&instance.RecycleDatabaseProcessorIntervalInMs, "recycle_database_processor_interval_in_ms", 86400000, "")
		fs.IntVar(&instance.MinProdReservedDays, "min_prod_reserved_days", 14, "")
		fs.IntVar(&instance.MinDevReservedDays, "min_dev_reserved_days", 7, "")
		fs.IntVar(&instance.StartNodeEngineMaxConcurrentCount, "start_node_engine_max_concurrent_count", 50, "")
		fs.IntVar(&instance.EndNodeEngineMaxConcurrentCount, "end_node_engine_max_concurrent_count", 50, "")
		fs.IntVar(&instance.CodeNodeEngineMaxConcurrentCount, "code_node_engine_max_concurrent_count", 50, "")
		fs.IntVar(&instance.LlmNodeEngineMaxConcurrentCount, "llm_node_engine_max_concurrent_count", 50, "")
		fs.IntVar(&instance.HttpRequestNodeEngineMaxConcurrentCount, "http_request_engine_max_concurrent_count", 50, "")
		fs.IntVar(&instance.IfElseNodeEngineMaxConcurrentCount, "if_else_node_engine_max_concurrent_count", 50, "")
		fs.IntVar(&instance.VariableAggregatorNodeEngineMaxConcurrentCount, "variable_aggregator_node_engine_max_concurrent_count", 50, "")
		fs.IntVar(&instance.IterationNodeEngineMaxConcurrentCount, "iteration_node_engine_max_concurrent_count", 50, "")
		fs.IntVar(&instance.IterationStartNodeEngineMaxConcurrentCount, "iteration_start_node_engine_max_concurrent_count", 50, "")
		fs.IntVar(&instance.ToolNodeEngineMaxConcurrentCount, "tool_node_engine_max_concurrent_count", 50, "")
		fs.IntVar(&instance.ListOperatorNodeEngineMaxConcurrentCount, "list_operator_node_engine_max_concurrent_count", 50, "")
		fs.IntVar(&instance.DifyTaskEngineMaxConcurrentCount, "dify_task_engine_max_concurrent_count", 10, "")
		fs.IntVar(&instance.N8NTaskEngineMaxConcurrentCount, "n8n_task_engine_max_concurrent_count", 10, "")
		fs.StringVar(&instance.JobPriority, "job_priority", "{}", "job1:1;job2:2;job3:3")
		fs.StringVar(&instance.LlmLimiterMap, "llm_limiter_map", "{}", "llm1:10;llm2:20") // JSON format
		fs.StringVar(&instance.DifyStoragePath, "dify_storage_path", instance.WorkRoot+"/runtime/privkeys/%s/private.pem", "Dify storage path")
		fs.IntVar(&instance.MaxConcurrentJobTasks, "max_concurrent_job_tasks", 10, "Max concurrent tasks per job")
		fs.IntVar(&instance.MaxConcurrentTotalTasks, "max_concurrent_total_tasks", 30, "Max concurrent total tasks across all jobs")
		replaceEnvValue(fs)
	})
	return instance
}

// replaces flag values with environment variable values if they exist.
func replaceEnvValue(flagSet *pflag.FlagSet) {
	flagSet.VisitAll(func(flag *pflag.Flag) {
		envValue := os.Getenv(strings.ToUpper(flag.Name))
		if envValue != "" {
			err := flagSet.Lookup(flag.Name).Value.Set(envValue)
			if err != nil {
				klog.ErrorS(err, "SetFlagFromEnvError", "FlagName", flag.Name, "EnvValue", envValue)
			}
		}
	})
}

func (m *Config) GetLlmLimiterMap() map[string]float64 {
	limiterMap := make(map[string]float64)
	limiterMapJson := m.LlmLimiterMap
	if limiterMapJson == "" {
		return make(map[string]float64)
	}
	err := json.Unmarshal([]byte(limiterMapJson), &limiterMap)
	if err != nil {
		klog.ErrorS(err, "loadLlmLimiterMap error")
		return make(map[string]float64)
	}
	return limiterMap
}

func (m *Config) GetPrivateKeyPath() string {
	return m.DifyStoragePath
}
