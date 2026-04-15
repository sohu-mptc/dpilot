package data

import (
	"database/sql"
	"fmt"
	"strings"
	"sync"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/sohu-mptc/dpilot/server/pkg/core/constant"
	"github.com/sohu-mptc/dpilot/server/pkg/core/models"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/data/datamodel"
	"k8s.io/klog/v2"
)

type MysqlSourceOperator struct {
	source    *models.DataSource
	transform *models.Transform
	db        *sql.DB
	tempTable string
	once      sync.Once
}

func NewMysqlSourceOperator(source *models.DataSource, transform *models.Transform) *MysqlSourceOperator {
	return &MysqlSourceOperator{
		source:    source,
		transform: transform,
	}
}

// getDB - Get database connection
func (m *MysqlSourceOperator) getDB() (*sql.DB, error) {
	if m.db != nil {
		return m.db, nil
	}

	// Build MySQL connection string with timeout parameters
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/?charset=utf8mb4&parseTime=True&loc=Local&timeout=10s&readTimeout=30s&writeTimeout=30s",
		m.source.Username, m.source.Password, m.source.Ip, m.source.Port)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open mysql connection: %w", err)
	}

	// Set connection pool parameters
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	klog.InfoS("Attempting to ping MySQL", "host", m.source.Ip, "port", m.source.Port)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping mysql at %s:%d: %w", m.source.Ip, m.source.Port, err)
	}
	klog.InfoS("MySQL connection established successfully", "host", m.source.Ip, "port", m.source.Port)

	m.db = db
	return m.db, nil
}

// createTempTable - Create temporary table
func (m *MysqlSourceOperator) createTempTable() error {
	db, err := m.getDB()
	if err != nil {
		return err
	}

	// Generate temp table name: keep database prefix (like db.table_temp_hash) to ensure MySQL knows which database to use
	sourceTable := m.transform.SourceTable
	dbPrefix := ""
	tableBaseName := sourceTable
	if idx := strings.LastIndex(sourceTable, "."); idx != -1 {
		dbPrefix = sourceTable[:idx+1] // include dot, like "mydb."
		tableBaseName = sourceTable[idx+1:]
	}
	m.tempTable = fmt.Sprintf("%s%s_temp_%d", dbPrefix, tableBaseName, m.hashString(sourceTable))

	// Build SQL for creating temporary table
	orderField := m.transform.RownumOrderField
	if orderField == "" {
		orderField = "id"
	}

	filter := ""
	if m.transform.Filter != "" {
		filter = fmt.Sprintf("WHERE %s", m.transform.Filter)
	}

	// Drop existing temp table first to avoid known issue with CREATE TABLE IF NOT EXISTS ... AS SELECT
	// when combined with window functions in MySQL that only inserts one row
	dropSQL := fmt.Sprintf("DROP TABLE IF EXISTS %s", m.tempTable)
	if _, err = db.Exec(dropSQL); err != nil {
		klog.ErrorS(err, "Failed to drop existing temp table", "sql", dropSQL)
		return fmt.Errorf("failed to drop existing temp table: %w", err)
	}

	createSQL := fmt.Sprintf(`CREATE TABLE %s AS
SELECT ROW_NUMBER() OVER (ORDER BY %s) AS %s, t.*
FROM %s t
%s`, m.tempTable, orderField, constant.RowNum, m.transform.SourceTable, filter)

	_, err = db.Exec(createSQL)
	if err != nil {
		klog.ErrorS(err, "Failed to create temp table", "sql", createSQL)
		return fmt.Errorf("failed to create temp table: %w", err)
	}

	klog.InfoS("Temp table created", "table", m.tempTable)
	return nil
}

// hashString - Simple string hash function
func (m *MysqlSourceOperator) hashString(s string) uint32 {
	var hash uint32 = 0
	for _, c := range s {
		hash = hash*31 + uint32(c)
	}
	return hash
}

// containsField - Check if field list contains specified field
func (m *MysqlSourceOperator) containsField(selectStat string, field string) bool {
	// Simple string contains check, may need more precise parsing
	// Handle common cases: field, field AS alias, table.field
	fields := strings.Split(selectStat, ",")
	for _, f := range fields {
		f = strings.TrimSpace(f)
		// Remove AS alias
		if idx := strings.Index(strings.ToUpper(f), " AS "); idx != -1 {
			f = strings.TrimSpace(f[:idx])
		}
		// Remove table name prefix
		if idx := strings.LastIndex(f, "."); idx != -1 {
			f = f[idx+1:]
		}
		if f == field || f == "*" {
			return true
		}
	}
	return false
}

// GetInputDatas - Query data from m.transform.SourceTable
// 1. If incremental_field is specified in m.transform, read data directly from transform.SourceTable; otherwise create temp table and read from temp table
// 2. Temp table only needs to be created once
func (m *MysqlSourceOperator) GetInputDatas(lastId any, limit int64) ([]*datamodel.InputData, error) {
	db, err := m.getDB()
	if err != nil {
		klog.InfoS("GetInputDatas.GetDBFailed", "err", err)
		return nil, err
	}

	var rows *sql.Rows
	var sqlStr string

	// If incremental_field is specified, read directly from source table
	if m.transform.IncrementalField != "" {
		order := m.transform.IncrementalOrder
		if order == "" {
			order = "ASC"
		}

		filter := ""
		if m.transform.Filter != "" {
			filter = fmt.Sprintf("AND (%s)", m.transform.Filter)
		}

		// Parse projection to get fields to query
		selectStat := m.transform.GetSelectFields()

		// Build SELECT statement: need to include incremental_field for ID extraction, but also include business fields
		// If selectStat already contains incremental_field, don't add it again
		selectFields := selectStat
		if !m.containsField(selectStat, m.transform.IncrementalField) {
			selectFields = fmt.Sprintf("%s, %s", m.transform.IncrementalField, selectStat)
		}

		sqlStr = fmt.Sprintf(
			"SELECT %s FROM %s WHERE %s > ? %s ORDER BY %s %s LIMIT ?",
			selectFields,
			m.transform.SourceTable,
			m.transform.IncrementalField,
			filter,
			m.transform.IncrementalField,
			order,
		)
		rows, err = db.Query(sqlStr, lastId, limit)
	} else {
		// Use temp table, only create once
		var createErr error
		m.once.Do(func() {
			createErr = m.createTempTable()
		})

		if createErr != nil {
			return nil, createErr
		}

		sqlStr = fmt.Sprintf(
			"SELECT * FROM %s WHERE %s > ? ORDER BY %s ASC LIMIT ?",
			m.tempTable, constant.RowNum, constant.RowNum,
		)
		klog.InfoS("GetInputDatas", "sqlStr", sqlStr)

		rows, err = db.Query(sqlStr, lastId, limit)
	}

	if err != nil {
		klog.ErrorS(err, "Failed to query input data", "sql", sqlStr)
		return nil, fmt.Errorf("failed to query input data: %w", err)
	}
	defer rows.Close()

	// Get column information
	columns, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("failed to get columns: %w", err)
	}

	result := make([]*datamodel.InputData, 0, limit)

	// Determine which field to use as ID (determined once outside the loop)
	var idField string
	if m.transform.IncrementalField != "" {
		idField = m.transform.IncrementalField
	} else {
		idField = constant.RowNum
	}

	for rows.Next() {
		// Create scan targets
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			klog.ErrorS(err, "Failed to scan row")
			continue
		}

		// Build data map
		dataMap := make(map[string]interface{})
		var id int64
		var idFound bool

		for i, col := range columns {
			val := values[i]
			if val != nil {
				// Extract ID - only extract when matching idField
				if col == idField {
					switch v := val.(type) {
					case int64:
						id = v
						idFound = true
					case int32:
						id = int64(v)
						idFound = true
					case int:
						id = int64(v)
						idFound = true
					case uint64:
						id = int64(v)
						idFound = true
					case uint32:
						id = int64(v)
						idFound = true
					case uint:
						id = int64(v)
						idFound = true
					case []byte:
						fmt.Sscanf(string(v), "%d", &id)
						idFound = true
					case string:
						fmt.Sscanf(v, "%d", &id)
						idFound = true
					default:
						klog.ErrorS(nil, "Unexpected ID type", "col", col, "type", fmt.Sprintf("%T", v), "value", v)
					}
				}

				// Add to dataMap - include all queried fields
				switch v := val.(type) {
				case []byte:
					dataMap[col] = string(v)
				default:
					dataMap[col] = v
				}
			}
		}

		if !idFound {
			klog.ErrorS(nil, "ID field not found in row", "idField", idField, "columns", columns, "dataMap", dataMap)
		}

		inputData := &datamodel.InputData{
			Id:   id,
			Data: dataMap,
		}
		klog.InfoS("GetInputDatas:RowData", "id", id, "idField", idField, "dataMap", dataMap)
		result = append(result, inputData)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return result, nil
}

// GetTotalRowCount - Get total row count of source table
func (m *MysqlSourceOperator) GetTotalRowCount() (int64, error) {
	db, err := m.getDB()
	if err != nil {
		klog.ErrorS(err, "GetTotalRowCount.GetDBFailed")
		return 0, err
	}

	filter := ""
	if m.transform.Filter != "" {
		filter = fmt.Sprintf("WHERE %s", m.transform.Filter)
	}

	sqlStr := fmt.Sprintf("SELECT COUNT(*) FROM %s %s", m.transform.SourceTable, filter)
	var count int64
	err = db.QueryRow(sqlStr).Scan(&count)
	if err != nil {
		klog.ErrorS(err, "Failed to get total row count", "sql", sqlStr)
		return 0, fmt.Errorf("failed to get total row count: %w", err)
	}

	klog.InfoS("GetTotalRowCount", "table", m.transform.SourceTable, "count", count)
	return count, nil
}
func (m *MysqlSourceOperator) Cleanup() error {
	if m.db != nil && m.tempTable != "" {
		dropSQL := fmt.Sprintf("DROP TABLE IF EXISTS %s", m.tempTable)
		if _, err := m.db.Exec(dropSQL); err != nil {
			klog.ErrorS(err, "Failed to drop temp table on cleanup", "table", m.tempTable)
		} else {
			klog.InfoS("Temp table dropped on cleanup", "table", m.tempTable)
		}
	}
	return m.Close()
}

// Close - Close database connection
func (m *MysqlSourceOperator) Close() error {
	if m.db != nil {
		return m.db.Close()
	}
	return nil
}