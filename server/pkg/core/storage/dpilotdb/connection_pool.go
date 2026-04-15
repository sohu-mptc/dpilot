package dpilotdb

import (
	"database/sql"
	"fmt"
	"sync"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
	"github.com/sohu-mptc/dpilot/server/cmd/dpilot/app/configuration"
	_ "modernc.org/sqlite"
)

// ConnectionPool manages database connection pools
type ConnectionPool struct {
	dpilotPool *sql.DB
	config     *configuration.EnvConfig
	mu         sync.RWMutex
}

var (
	poolInstance *ConnectionPool
	poolOnce     sync.Once
)

// GetConnectionPool returns singleton connection pool instance
func GetConnectionPool(config *configuration.EnvConfig) (*ConnectionPool, error) {
	var err error
	poolOnce.Do(func() {
		poolInstance = &ConnectionPool{
			config: config,
		}
		err = poolInstance.initialize()
	})
	return poolInstance, err
}

func (p *ConnectionPool) initialize() error {
	var err error

	// Initialize Dpilot connection pool
	dbType := p.config.DpilotDB.Type
	if dbType == "" {
		dbType = DBTypeSQLite
	}

	driver := getDriverName(dbType)
	dpilotConnStr := p.getDpilotConnStr(dbType)
	p.dpilotPool, err = sql.Open(driver, dpilotConnStr)
	if err != nil {
		return fmt.Errorf("failed to open dpilot connection pool: %w", err)
	}

	// Set connection pool parameters based on database type
	if dbType == DBTypeSQLite {
		// SQLite has limited concurrent write support, use fewer connections
		p.dpilotPool.SetMaxOpenConns(5)
		p.dpilotPool.SetMaxIdleConns(2)
	} else {
		// PostgreSQL/MySQL use more connections
		p.dpilotPool.SetMaxOpenConns(25)
		p.dpilotPool.SetMaxIdleConns(5)
	}

	return nil
}

func (p *ConnectionPool) getDpilotConnStr(dbType string) string {
	dpilotDbConfig := p.config.DpilotDB
	switch dbType {
	case DBTypeMySQL:
		// user:password@tcp(host:port)/dbname?charset=utf8mb4&parseTime=True&loc=Local
		return fmt.Sprintf(
			"%s:%s@tcp(%s:%d)/dpilot?charset=utf8mb4&parseTime=True&loc=Asia%%2FShanghai&timeout=%ds",
			dpilotDbConfig.User, dpilotDbConfig.Password, dpilotDbConfig.Host, dpilotDbConfig.Port, dpilotDbConfig.ConnectTimeout)
	case DBTypePostgres:
		sslMode := "disable"
		if dpilotDbConfig.SslMode != "" {
			sslMode = dpilotDbConfig.SslMode
		}
		return fmt.Sprintf(
			"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s connect_timeout=%d timezone=Asia/Shanghai",
			dpilotDbConfig.Host, dpilotDbConfig.Port, dpilotDbConfig.User, dpilotDbConfig.Password, "dpilot", sslMode, dpilotDbConfig.ConnectTimeout)
	case DBTypeSQLite:
		fallthrough
	default:
		// SQLite uses file path, default in current directory
		return "./dpilot.db"
	}
}

// GetSchedulerDB returns the Scheduler database connection pool (dpilot)
func (p *ConnectionPool) GetSchedulerDB() *sql.DB {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.dpilotPool
}

// GetDpilotDB returns the Dpilot database connection pool
func (p *ConnectionPool) GetDpilotDB() *sql.DB {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.dpilotPool
}

// Close closes all connection pools
func (p *ConnectionPool) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.dpilotPool != nil {
		if err := p.dpilotPool.Close(); err != nil {
			return fmt.Errorf("failed to close dpilot pool: %w", err)
		}
	}
	return nil
}