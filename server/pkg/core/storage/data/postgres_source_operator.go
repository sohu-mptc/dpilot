package data

import (
	"database/sql"
	"fmt"
	"strings"
	"sync"

	_ "github.com/lib/pq"
	"github.com/sohu-mptc/dpilot/server/pkg/core/constant"
	"github.com/sohu-mptc/dpilot/server/pkg/core/models"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/data/datamodel"
	"k8s.io/klog/v2"
)

type PostgresSourceOperator struct {
	source    *models.DataSource
	transform *models.Transform
	db        *sql.DB
	tempTable string
	once      sync.Once
}

func NewPostgresSourceOperator(source *models.DataSource, transform *models.Transform) *PostgresSourceOperator {
	return &PostgresSourceOperator{
		source:    source,
		transform: transform,
	}
}

// getDB - Get database connection
func (p *PostgresSourceOperator) getDB() (*sql.DB, error) {
	if p.db != nil {
		return p.db, nil
	}

	// Extract database name from SourceTable (format: database.table)
	// PostgreSQL requires database name in DSN
	dbName := ""
	tableName := p.transform.SourceTable

	if strings.Contains(p.transform.SourceTable, ".") {
		parts := strings.SplitN(p.transform.SourceTable, ".", 2)
		dbName = parts[0]
		tableName = parts[1]
	}

	// PostgreSQL connection string format, add database name
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s sslmode=disable",
		p.source.Ip, p.source.Port, p.source.Username, p.source.Password)

	if dbName != "" {
		dsn = fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
			p.source.Ip, p.source.Port, p.source.Username, p.source.Password, dbName)
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open postgres connection: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping postgres: %w", err)
	}

	p.db = db

	// Update SourceTable to table name without database name
	p.transform.SourceTable = tableName

	return p.db, nil
}

// createTempTable - Create temporary table
func (p *PostgresSourceOperator) createTempTable() error {
	db, err := p.getDB()
	if err != nil {
		return err
	}

	// Generate temporary table name
	p.tempTable = fmt.Sprintf("%s_temp_%d", p.transform.SourceTable, p.hashString(p.transform.SourceTable))

	// Build SQL for creating temporary table
	orderField := p.transform.RownumOrderField
	if orderField == "" {
		orderField = "id"
	}

	filter := ""
	if p.transform.Filter != "" {
		filter = fmt.Sprintf("WHERE %s", p.transform.Filter)
	}

	// PostgreSQL uses ROW_NUMBER() window function
	createSQL := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s AS
		SELECT ROW_NUMBER() OVER (ORDER BY %s) AS %s, t.*
		FROM %s t
		%s
	`, p.tempTable, orderField, constant.RowNum, p.transform.SourceTable, filter)

	_, err = db.Exec(createSQL)
	if err != nil {
		klog.ErrorS(err, "Failed to create temp table", "sql", createSQL)
		return fmt.Errorf("failed to create temp table: %w", err)
	}

	klog.InfoS("Temp table created", "table", p.tempTable)
	return nil
}

// hashString - Simple string hash function
func (p *PostgresSourceOperator) hashString(s string) uint32 {
	var hash uint32 = 0
	for _, c := range s {
		hash = hash*31 + uint32(c)
	}
	return hash
}

// containsField - Check if field list contains specified field
func (p *PostgresSourceOperator) containsField(selectStat string, field string) bool {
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

// GetInputDatas - Query data from p.transform.SourceTable
// 1. If incremental_field is specified in p.transform, read data directly from transform.SourceTable; otherwise create temp table and read from temp table
// 2. Temp table only needs to be created once
func (p *PostgresSourceOperator) GetInputDatas(lastId any, limit int64) ([]*datamodel.InputData, error) {
	db, err := p.getDB()
	if err != nil {
		return nil, err
	}

	var rows *sql.Rows
	var sqlStr string

	// If incremental_field is specified, read directly from source table
	if p.transform.IncrementalField != "" {
		order := p.transform.IncrementalOrder
		if order == "" {
			order = "ASC"
		}

		filter := ""
		if p.transform.Filter != "" {
			filter = fmt.Sprintf("AND (%s)", p.transform.Filter)
		}

		// Parse projection to get fields to query
		selectStat := p.transform.GetSelectFields()

		// Build SELECT statement: need to include incremental_field for ID extraction, but also include business fields
		// If selectStat already contains incremental_field, don't add it again
		selectFields := selectStat
		if !p.containsField(selectStat, p.transform.IncrementalField) {
			selectFields = fmt.Sprintf("%s, %s", p.transform.IncrementalField, selectStat)
		}

		// PostgreSQL uses $1, $2 as placeholders
		sqlStr = fmt.Sprintf(
			"SELECT %s FROM %s WHERE %s > $1 %s ORDER BY %s %s LIMIT $2",
			selectFields,
			p.transform.SourceTable,
			p.transform.IncrementalField,
			filter,
			p.transform.IncrementalField,
			order,
		)
		klog.InfoS("GetInputDatas", "sqlStr", sqlStr, "IncrementalField", p.transform.IncrementalField)

		rows, err = db.Query(sqlStr, lastId, limit)
	} else {
		// Use temp table, only create once
		var createErr error
		p.once.Do(func() {
			createErr = p.createTempTable()
		})

		if createErr != nil {
			return nil, createErr
		}

		sqlStr = fmt.Sprintf(
			"SELECT * FROM %s WHERE %s > $1 ORDER BY %s ASC LIMIT $2",
			p.tempTable, constant.RowNum, constant.RowNum,
		)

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

	// Determine which field to use as ID
	var idField string
	if p.transform.IncrementalField != "" {
		idField = p.transform.IncrementalField
	} else {
		idField = constant.RowNum
	}
	klog.InfoS("GetInputDatas:IDField", "idField", idField, "IncrementalField", p.transform.IncrementalField)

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
		var id int64 = 0
		var idFound bool = false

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
func (p *PostgresSourceOperator) GetTotalRowCount() (int64, error) {
	db, err := p.getDB()
	if err != nil {
		klog.ErrorS(err, "GetTotalRowCount.GetDBFailed")
		return 0, err
	}

	filter := ""
	if p.transform.Filter != "" {
		filter = fmt.Sprintf("WHERE %s", p.transform.Filter)
	}

	sqlStr := fmt.Sprintf("SELECT COUNT(*) FROM %s %s", p.transform.SourceTable, filter)
	var count int64
	err = db.QueryRow(sqlStr).Scan(&count)
	if err != nil {
		klog.ErrorS(err, "Failed to get total row count", "sql", sqlStr)
		return 0, fmt.Errorf("failed to get total row count: %w", err)
	}

	klog.InfoS("GetTotalRowCount", "table", p.transform.SourceTable, "count", count)
	return count, nil
}

// Cleanup - Release all resources: first delete temp table, then close database connection
func (p *PostgresSourceOperator) Cleanup() error {
	if p.db != nil && p.tempTable != "" {
		dropSQL := fmt.Sprintf("DROP TABLE IF EXISTS %s", p.tempTable)
		if _, err := p.db.Exec(dropSQL); err != nil {
			klog.ErrorS(err, "Failed to drop temp table on cleanup", "table", p.tempTable)
		} else {
			klog.InfoS("Temp table dropped on cleanup", "table", p.tempTable)
		}
	}
	return p.Close()
}

// Close - Close database connection
func (p *PostgresSourceOperator) Close() error {
	if p.db != nil {
		return p.db.Close()
	}
	return nil
}