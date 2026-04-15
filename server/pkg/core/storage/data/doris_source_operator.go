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

type DorisSourceOperator struct {
	source    *models.DataSource
	transform *models.Transform
	db        *sql.DB
	tempTable string
	once      sync.Once
}

func NewDorisSourceOperator(source *models.DataSource, transform *models.Transform) *DorisSourceOperator {
	return &DorisSourceOperator{
		source:    source,
		transform: transform,
	}
}

// getDB - Get database connection
func (d *DorisSourceOperator) getDB() (*sql.DB, error) {
	if d.db != nil {
		return d.db, nil
	}

	// Doris uses MySQL protocol, connection string format is same as MySQL
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/?charset=utf8mb4&parseTime=True&loc=Local&timeout=10s&readTimeout=30s&writeTimeout=30s",
		d.source.Username, d.source.Password, d.source.Ip, d.source.Port)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open doris connection: %w", err)
	}

	// Set connection pool parameters
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	klog.InfoS("Attempting to ping Doris", "host", d.source.Ip, "port", d.source.Port)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping doris at %s:%d: %w", d.source.Ip, d.source.Port, err)
	}
	klog.InfoS("Doris connection established successfully", "host", d.source.Ip, "port", d.source.Port)

	d.db = db
	return d.db, nil
}

// createTempTable - Create temporary table
func (d *DorisSourceOperator) createTempTable() error {
	db, err := d.getDB()
	if err != nil {
		return err
	}

	// Generate temp table name: keep database prefix to ensure Doris knows which database to use
	sourceTable := d.transform.SourceTable
	dbPrefix := ""
	tableBaseName := sourceTable
	if idx := strings.LastIndex(sourceTable, "."); idx != -1 {
		dbPrefix = sourceTable[:idx+1] // include dot, like "mydb."
		tableBaseName = sourceTable[idx+1:]
	}
	d.tempTable = fmt.Sprintf("%s%s_temp_%d", dbPrefix, tableBaseName, d.hashString(sourceTable))

	// Build SQL for creating temporary table
	orderField := d.transform.RownumOrderField
	if orderField == "" {
		orderField = "id"
	}

	filter := ""
	if d.transform.Filter != "" {
		filter = fmt.Sprintf("WHERE %s", d.transform.Filter)
	}

	// Drop existing temp table first to avoid known issue with CREATE TABLE IF NOT EXISTS ... AS SELECT
	// when combined with window functions that only inserts one row
	dropSQL := fmt.Sprintf("DROP TABLE IF EXISTS %s", d.tempTable)
	if _, err = db.Exec(dropSQL); err != nil {
		klog.ErrorS(err, "Failed to drop existing temp table", "sql", dropSQL)
		return fmt.Errorf("failed to drop existing temp table: %w", err)
	}

	createSQL := fmt.Sprintf(`CREATE TABLE %s AS
SELECT ROW_NUMBER() OVER (ORDER BY %s) AS %s, t.*
FROM %s t
%s`, d.tempTable, orderField, constant.RowNum, d.transform.SourceTable, filter)

	_, err = db.Exec(createSQL)
	if err != nil {
		klog.ErrorS(err, "Failed to create temp table", "sql", createSQL)
		return fmt.Errorf("failed to create temp table: %w", err)
	}

	klog.InfoS("Temp table created", "table", d.tempTable)
	return nil
}

// hashString - Simple string hash function
func (d *DorisSourceOperator) hashString(s string) uint32 {
	var hash uint32 = 0
	for _, c := range s {
		hash = hash*31 + uint32(c)
	}
	return hash
}

// containsField - Check if field list contains specified field
func (d *DorisSourceOperator) containsField(selectStat string, field string) bool {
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

// GetInputDatas - Query data from d.transform.SourceTable
func (d *DorisSourceOperator) GetInputDatas(lastId any, limit int64) ([]*datamodel.InputData, error) {
	db, err := d.getDB()
	if err != nil {
		klog.InfoS("GetInputDatas.GetDBFailed", "err", err)
		return nil, err
	}

	var rows *sql.Rows
	var sqlStr string

	// If incremental_field is specified, read directly from source table
	if d.transform.IncrementalField != "" {
		order := d.transform.IncrementalOrder
		if order == "" {
			order = "ASC"
		}

		filter := ""
		if d.transform.Filter != "" {
			filter = fmt.Sprintf("AND (%s)", d.transform.Filter)
		}

		// Parse projection to get fields to query
		selectStat := d.transform.GetSelectFields()

		// Build SELECT statement
		selectFields := selectStat
		if !d.containsField(selectStat, d.transform.IncrementalField) {
			selectFields = fmt.Sprintf("%s, %s", d.transform.IncrementalField, selectStat)
		}

		// Doris doesn't support prepared statements, concatenate SQL directly
		sqlStr = fmt.Sprintf(
			"SELECT %s FROM %s WHERE %s > %v %s ORDER BY %s %s LIMIT %d",
			selectFields,
			d.transform.SourceTable,
			d.transform.IncrementalField,
			lastId,
			filter,
			d.transform.IncrementalField,
			order,
			limit,
		)
		klog.InfoS("GetInputDatas", "sqlStr", sqlStr, "IncrementalField", d.transform.IncrementalField)

		rows, err = db.Query(sqlStr)
	} else {
		// Use temp table, create only once
		var createErr error
		d.once.Do(func() {
			createErr = d.createTempTable()
		})

		if createErr != nil {
			return nil, createErr
		}

		// Doris doesn't support prepared statements, concatenate SQL directly
		sqlStr = fmt.Sprintf(
			"SELECT * FROM %s WHERE %s > %v ORDER BY %s ASC LIMIT %d",
			d.tempTable,
			constant.RowNum,
			lastId,
			constant.RowNum,
			limit,
		)
		klog.InfoS("GetInputDatas", "sqlStr", sqlStr)

		rows, err = db.Query(sqlStr)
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

	// Get column type information
	columnTypes, err := rows.ColumnTypes()
	if err != nil {
		return nil, fmt.Errorf("failed to get column types: %w", err)
	}

	result := make([]*datamodel.InputData, 0, limit)

	// Determine which field to use as ID
	var idField string
	if d.transform.IncrementalField != "" {
		idField = d.transform.IncrementalField
	} else {
		idField = constant.RowNum
	}
	klog.InfoS("GetInputDatas:IDField", "idField", idField, "IncrementalField", d.transform.IncrementalField)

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
				// Extract ID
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
					// Determine if conversion to number is needed based on column type
					colType := columnTypes[i].DatabaseTypeName()
					// Doris numeric types: TINYINT, SMALLINT, INT, BIGINT, LARGEINT, FLOAT, DOUBLE, DECIMAL
					if strings.Contains(strings.ToUpper(colType), "INT") ||
						strings.Contains(strings.ToUpper(colType), "FLOAT") ||
						strings.Contains(strings.ToUpper(colType), "DOUBLE") ||
						strings.Contains(strings.ToUpper(colType), "DECIMAL") {
						// Try to convert to number
						strVal := string(v)
						if intVal, err := fmt.Sscanf(strVal, "%d", new(int64)); err == nil && intVal == 1 {
							var num int64
							fmt.Sscanf(strVal, "%d", &num)
							dataMap[col] = num
						} else if floatVal, err := fmt.Sscanf(strVal, "%f", new(float64)); err == nil && floatVal == 1 {
							var num float64
							fmt.Sscanf(strVal, "%f", &num)
							dataMap[col] = num
						} else {
							dataMap[col] = strVal
						}
					} else {
						dataMap[col] = string(v)
					}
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
func (d *DorisSourceOperator) GetTotalRowCount() (int64, error) {
	db, err := d.getDB()
	if err != nil {
		klog.ErrorS(err, "GetTotalRowCount.GetDBFailed")
		return 0, err
	}

	filter := ""
	if d.transform.Filter != "" {
		filter = fmt.Sprintf("WHERE %s", d.transform.Filter)
	}

	sqlStr := fmt.Sprintf("SELECT COUNT(*) FROM %s %s", d.transform.SourceTable, filter)
	var count int64
	err = db.QueryRow(sqlStr).Scan(&count)
	if err != nil {
		klog.ErrorS(err, "Failed to get total row count", "sql", sqlStr)
		return 0, fmt.Errorf("failed to get total row count: %w", err)
	}

	klog.InfoS("GetTotalRowCount", "table", d.transform.SourceTable, "count", count)
	return count, nil
}

// Cleanup - Release all resources: first delete temp table, then close database connection
func (d *DorisSourceOperator) Cleanup() error {
	if d.db != nil && d.tempTable != "" {
		dropSQL := fmt.Sprintf("DROP TABLE IF EXISTS %s", d.tempTable)
		if _, err := d.db.Exec(dropSQL); err != nil {
			klog.ErrorS(err, "Failed to drop temp table on cleanup", "table", d.tempTable)
		} else {
			klog.InfoS("Temp table dropped on cleanup", "table", d.tempTable)
		}
	}
	return d.Close()
}

// Close - Close database connection
func (d *DorisSourceOperator) Close() error {
	if d.db != nil {
		return d.db.Close()
	}
	return nil
}