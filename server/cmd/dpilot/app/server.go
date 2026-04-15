package app

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/sohu-mptc/dpilot/server/cmd/dpilot/app/configuration"
	"github.com/sohu-mptc/dpilot/server/pkg/core"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"k8s.io/klog/v2"
)

const (
	componentName = "DPilot"
)

// findInitSQLPath 查找 init.sql 文件路径
// 优先级：当前目录 -> 相对于可执行文件的 conf 目录
// dbType: postgres, mysql, sqlite
func findInitSQLPath(dbType string) string {
	// 确定文件名
	var fileName string
	switch dbType {
	case dpilotdb.DBTypePostgres:
		fileName = "init.postgres.sql"
	case dpilotdb.DBTypeMySQL:
		fileName = "init.mysql.sql"
	case dpilotdb.DBTypeSQLite:
		fallthrough
	default:
		fileName = "init.sqlite.sql"
	}

	// 1. 尝试当前工作目录的数据库特定文件
	if _, err := os.Stat("./conf/" + fileName); err == nil {
		return "./conf/" + fileName
	}

	// 2. 尝试当前工作目录的通用 init.sql（向后兼容）
	if _, err := os.Stat("./conf/init.sql"); err == nil {
		return "./conf/init.sql"
	}

	// 3. 尝试相对于可执行文件所在目录的数据库特定文件
	exePath, err := os.Executable()
	if err == nil {
		exeDir := filepath.Dir(exePath)
		relPath := filepath.Join(exeDir, "conf", fileName)
		if _, err := os.Stat(relPath); err == nil {
			return relPath
		}

		// 4. 尝试相对于可执行文件所在目录的通用 init.sql（向后兼容）
		relPath = filepath.Join(exeDir, "conf", "init.sql")
		if _, err := os.Stat(relPath); err == nil {
			return relPath
		}
	}

	// 5. 返回默认路径（会在 ReadFile 时报错）
	return "./conf/" + fileName
}

func NewDPilotCommand(stopCh <-chan struct{}) *cobra.Command {
	// cleanFlagSet
	cleanFlagSet := pflag.NewFlagSet(componentName, pflag.ContinueOnError)

	// cmd
	cmd := &cobra.Command{
		Use:                componentName,
		Long:               componentName,
		DisableFlagParsing: true,
		Run: func(cmd *cobra.Command, args []string) {
			cleanFlagSet.String("db", "", "")
			cleanFlagSet.String("log_config", "", "Path to log configuration file")

			// use flagSet to parse cmdline
			if err := cleanFlagSet.Parse(args); err != nil {
				_ = cmd.Usage()
				_ = fmt.Errorf("ParseFlagError: %+v", err)
				return
			}

			// Load log config if specified
			logConfigFile, _ := cleanFlagSet.GetString("log_config")
			if logConfigFile != "" {
				configuration.LoadLogConfig(logConfigFile)
			}
			// Pre-load .env file before parsing flags to allow env var overrides from .env
			// Try to load .env from current directory and parent directory before LoadFlags
			pwd, _ := os.Getwd()
			envPaths := []string{
				filepath.Join(pwd, ".env"),       // current directory
				filepath.Join(pwd, "..", ".env"), // parent directory
			}
			loaded := false
			for _, envPath := range envPaths {
				if err := configuration.LoadEnvFile(envPath); err == nil {
					klog.InfoS("## Env Config ##", "fileName", envPath, "status", "pre-loaded before flags")
					loaded = true
					break
				}
			}
			if !loaded {
				klog.InfoS("## Env Config ##", "info", "no .env file found before flag parsing, using defaults and system environment")
			}
			// Now load flags with .env environment variables already applied
			config := configuration.LoadFlags()
			envConfig, err := configuration.LoadConfig(config)
			if err != nil {
				klog.ErrorS(err, "LoadConfigFailed")
				klog.Flush()
				time.Sleep(2 * time.Second)
				os.Exit(1)
			}

			if err := ensureDPilotDBInitialized(envConfig); err != nil {
				klog.ErrorS(err, "DPilotDBInitializedFailed")
				return
			}

			dpilotInst, err := core.NewDPilot(envConfig)
			if err != nil {
				klog.ErrorS(err, "NewDPilotFailed")
				klog.Flush()
				time.Sleep(2 * time.Second)
				os.Exit(1)
			}
			if err = dpilotInst.Run(stopCh); err != nil {
				klog.ErrorS(err, "StartDPilotFailed")
				klog.Flush()
				time.Sleep(2 * time.Second)
				os.Exit(1)
			}
		},
	}
	return cmd
}

func ensureDPilotDBInitialized(config *configuration.EnvConfig) error {
	dbType := config.DpilotDB.Type
	if dbType == "" {
		dbType = dpilotdb.DBTypeSQLite
	}

	klog.InfoS("初始化数据库", "type", dbType)

	switch dbType {
	case dpilotdb.DBTypePostgres:
		return ensurePostgresDBInitialized(config, dbType)
	case dpilotdb.DBTypeMySQL:
		return ensureMySQLDBInitialized(config, dbType)
	case dpilotdb.DBTypeSQLite:
		fallthrough
	default:
		return ensureSQLiteDBInitialized(config, dbType)
	}
}

func ensurePostgresDBInitialized(config *configuration.EnvConfig, dbType string) error {
	// 1. 连接到默认的 postgres 数据库，检查 dpilot 数据库是否存在
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		config.DpilotDB.User,
		config.DpilotDB.Password,
		config.DpilotDB.Host,
		config.DpilotDB.Port,
		"postgres")
	klog.InfoS("连接到 Postgres", "DSN", dsn)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		klog.ErrorS(err, "连接 postgres 数据库失败")
		return err
	}
	defer db.Close()

	// 检查 dpilot 数据库是否存在
	var dbExists bool
	err = db.QueryRow("SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = 'dpilot')").Scan(&dbExists)
	if err != nil {
		klog.ErrorS(err, "检查数据库是否存在失败")
		return err
	}

	// 如果数据库不存在，则创建
	if !dbExists {
		klog.InfoS("dpilot 数据库不存在，正在创建...", "database", "dpilot")
		_, err = db.Exec("CREATE DATABASE dpilot")
		if err != nil {
			klog.ErrorS(err, "创建数据库失败")
			return err
		}
		klog.InfoS("dpilot 数据库创建成功", "database", "dpilot")
	} else {
		klog.InfoS("dpilot 数据库已存在", "database", "dpilot")
	}

	// 关闭 postgres 连接
	if err = db.Close(); err != nil {
		klog.ErrorS(err, "关闭 postgres 连接失败")
		return err
	}

	// 2. 连接到 dpilot 数据库，检查并创建表
	dsn = fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		config.DpilotDB.User,
		config.DpilotDB.Password,
		config.DpilotDB.Host,
		config.DpilotDB.Port,
		"dpilot")

	db, err = sql.Open("postgres", dsn)
	if err != nil {
		klog.ErrorS(err, "连接 dpilot 数据库失败")
		return err
	}
	defer db.Close()

	// 读取 init.sql 文件
	sqlPath := findInitSQLPath(dbType)
	klog.InfoS("加载数据库初始化文件", "path", sqlPath, "db_type", dbType)
	sqlBytes, err := os.ReadFile(sqlPath)
	if err != nil {
		klog.ErrorS(err, "读取 init.sql 文件失败", "path", sqlPath)
		return err
	}
	sqlContent := string(sqlBytes)

	// 定义需要检查的表列表
	requiredTables := []string{
		"users",
		"dify_config",
		"n8n_config",
		"service_configs",
		"job",
		"execute_record",
		"dify_func",
		"jobs",
		"job_executions",
		"job_execution_progress",
	}

	// 检查所有表是否存在
	allTablesExist := true
	missingTables := []string{}
	for _, tableName := range requiredTables {
		var tableExists bool
		err = db.QueryRow("SELECT EXISTS(SELECT 1 FROM information_schema.tables WHERE table_schema = 'public' AND table_name = $1)", tableName).Scan(&tableExists)
		if err != nil {
			klog.ErrorS(err, "检查表是否存在失败", "table", tableName)
			return err
		}
		if !tableExists {
			allTablesExist = false
			missingTables = append(missingTables, tableName)
		}
	}

	// 如果有表不存在，执行 init.sql 创建所有表
	if !allTablesExist {
		klog.InfoS("检测到缺失的表，正在创建...", "missing_tables", missingTables)

		// 直接执行整个 SQL 文件内容，PostgreSQL 可以处理多条语句
		_, err := db.Exec(sqlContent)
		if err != nil {
			klog.ErrorS(err, "执行 init.sql 失败")
			return err
		}
		klog.InfoS("所有表创建成功")
	} else {
		klog.InfoS("所有表已存在，跳过初始化")
	}

	return nil
}

func ensureMySQLDBInitialized(config *configuration.EnvConfig, dbType string) error {
	// MySQL 需要先连接到服务器，创建数据库（如果需要），然后连接到该数据库创建表
	// 这里简化处理，假设数据库已存在，直接连接并检查表
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/dpilot?charset=utf8mb4&parseTime=True&loc=Asia%%2FShanghai&timeout=%ds",
		config.DpilotDB.User,
		config.DpilotDB.Password,
		config.DpilotDB.Host,
		config.DpilotDB.Port,
		config.DpilotDB.ConnectTimeout)

	klog.InfoS("连接到 MySQL", "DSN", dsn)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		klog.ErrorS(err, "连接 MySQL 数据库失败")
		return err
	}
	defer db.Close()

	// 读取 init.sql 文件
	sqlPath := findInitSQLPath(dbType)
	klog.InfoS("加载数据库初始化文件", "path", sqlPath, "db_type", dbType)
	sqlBytes, err := os.ReadFile(sqlPath)
	if err != nil {
		klog.ErrorS(err, "读取 init.sql 文件失败", "path", sqlPath)
		return err
	}
	sqlContent := string(sqlBytes)

	// 定义需要检查的表列表
	requiredTables := []string{
		"users",
		"dify_config",
		"n8n_config",
		"service_configs",
		"job",
		"execute_record",
		"dify_func",
		"jobs",
		"job_executions",
		"job_execution_progress",
	}

	// 检查所有表是否存在
	allTablesExist := true
	missingTables := []string{}
	for _, tableName := range requiredTables {
		var tableExists bool
		err = db.QueryRow("SELECT EXISTS(SELECT 1 FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = ?)", tableName).Scan(&tableExists)
		if err != nil {
			klog.ErrorS(err, "检查表是否存在失败", "table", tableName)
			return err
		}
		if !tableExists {
			allTablesExist = false
			missingTables = append(missingTables, tableName)
		}
	}

	// 如果有表不存在，执行 init.sql 创建所有表
	if !allTablesExist {
		klog.InfoS("检测到缺失的表，正在创建...", "missing_tables", missingTables)

		// MySQL 需要逐条执行语句
		statements := splitSQLStatements(sqlContent)
		for _, stmt := range statements {
			stmt = strings.TrimSpace(stmt)
			if stmt == "" || strings.HasPrefix(stmt, "--") {
				continue
			}
			_, err := db.Exec(stmt)
			if err != nil {
				klog.ErrorS(err, "执行 SQL 失败", "statement", stmt)
				return err
			}
		}
		klog.InfoS("所有表创建成功")
	} else {
		klog.InfoS("所有表已存在，跳过初始化")
	}

	return nil
}

func ensureSQLiteDBInitialized(config *configuration.EnvConfig, dbType string) error {
	// SQLite 使用文件路径
	dbPath := "./dpilot.db"
	klog.InfoS("连接到 SQLite", "path", dbPath)

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		klog.ErrorS(err, "连接 SQLite 数据库失败")
		return err
	}
	defer db.Close()

	// 读取 init.sql 文件
	sqlPath := findInitSQLPath(dbType)
	klog.InfoS("加载数据库初始化文件", "path", sqlPath, "db_type", dbType)
	sqlBytes, err := os.ReadFile(sqlPath)
	if err != nil {
		klog.ErrorS(err, "读取 init.sql 文件失败", "path", sqlPath)
		return err
	}
	sqlContent := string(sqlBytes)

	// 定义需要检查的表列表
	requiredTables := []string{
		"users",
		"dify_config",
		"n8n_config",
		"service_configs",
		"job",
		"execute_record",
		"dify_func",
		"jobs",
		"job_executions",
		"job_execution_progress",
	}

	// 检查所有表是否存在
	allTablesExist := true
	missingTables := []string{}
	for _, tableName := range requiredTables {
		var tableExists bool
		err = db.QueryRow("SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE type='table' AND name=?)", tableName).Scan(&tableExists)
		if err != nil {
			klog.ErrorS(err, "检查表是否存在失败", "table", tableName)
			return err
		}
		if !tableExists {
			allTablesExist = false
			missingTables = append(missingTables, tableName)
		}
	}

	// 如果有表不存在，执行 init.sql 创建所有表
	if !allTablesExist {
		klog.InfoS("检测到缺失的表，正在创建...", "missing_tables", missingTables)

		// SQLite 需要逐条执行语句
		statements := splitSQLStatements(sqlContent)
		for _, stmt := range statements {
			stmt = strings.TrimSpace(stmt)
			if stmt == "" || strings.HasPrefix(stmt, "--") {
				continue
			}
			_, err := db.Exec(stmt)
			if err != nil {
				klog.ErrorS(err, "执行 SQL 失败", "statement", stmt)
				return err
			}
		}
		klog.InfoS("所有表创建成功")
	} else {
		klog.InfoS("所有表已存在，跳过初始化")
	}

	return nil
}

// splitSQLStatements 将 SQL 内容按分号分割成多条语句
func splitSQLStatements(sqlContent string) []string {
	var statements []string
	var currentStmt strings.Builder
	inSingleQuote := false
	inDoubleQuote := false

	for _, c := range sqlContent {
		switch c {
		case '\'':
			inSingleQuote = !inSingleQuote
			currentStmt.WriteRune(c)
		case '"':
			inDoubleQuote = !inDoubleQuote
			currentStmt.WriteRune(c)
		case ';':
			if !inSingleQuote && !inDoubleQuote {
				statements = append(statements, currentStmt.String())
				currentStmt.Reset()
			} else {
				currentStmt.WriteRune(c)
			}
		default:
			currentStmt.WriteRune(c)
		}
	}

	if currentStmt.Len() > 0 {
		statements = append(statements, currentStmt.String())
	}

	return statements
}