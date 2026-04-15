package data

import (
	"database/sql"
	"fmt"
	"strings"

	_ "github.com/go-sql-driver/mysql"
	"github.com/sohu-mptc/dpilot/server/pkg/core/constant"
	"github.com/sohu-mptc/dpilot/server/pkg/core/models"
	"k8s.io/klog/v2"
)

type DorisSinkOperator struct {
	sink        *models.DataSource
	sinkTable   string
	db          *sql.DB
	tableSchema map[string]*ColumnInfo // Cache table column information
}

// ColumnInfo - Column information
type ColumnInfo struct {
	Name       string
	IsKey      bool
	IsNullable bool
	DataType   string
	IsAutoInc  bool // Whether it's an auto-increment field
}

func NewDorisSinkOperator(sink *models.DataSource, sinkTable string) *DorisSinkOperator {
	return &DorisSinkOperator{
		sink:      sink,
		sinkTable: sinkTable,
	}
}

// getDB - Get database connection
func (d *DorisSinkOperator) getDB() (*sql.DB, error) {
	if d.db != nil {
		return d.db, nil
	}

	// Doris uses MySQL protocol, connection string format is same as MySQL
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/?charset=utf8mb4&parseTime=True&loc=Local",
		d.sink.Username, d.sink.Password, d.sink.Ip, d.sink.Port)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open doris connection: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping doris: %w", err)
	}

	d.db = db
	return d.db, nil
}

// getTableSchema - Get all column information of table
func (d *DorisSinkOperator) getTableSchema() (map[string]*ColumnInfo, error) {
	if d.tableSchema != nil {
		return d.tableSchema, nil
	}

	db, err := d.getDB()
	if err != nil {
		return nil, err
	}

	// Parse table name: database.table
	parts := strings.Split(d.sinkTable, ".")
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid table name format, expected 'database.table', got '%s'", d.sinkTable)
	}
	dbName := parts[0]
	tableName := parts[1]

	// Query table structure, including detailed column information
	query := fmt.Sprintf(`
		SELECT
			COLUMN_NAME,
			COLUMN_KEY,
			IS_NULLABLE,
			DATA_TYPE,
			EXTRA
		FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = '%s' AND TABLE_NAME = '%s'
		ORDER BY ORDINAL_POSITION
	`, dbName, tableName)

	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query table schema: %w", err)
	}
	defer rows.Close()

	schema := make(map[string]*ColumnInfo)
	for rows.Next() {
		var colName, colKey, isNullable, dataType, extra string
		if err := rows.Scan(&colName, &colKey, &isNullable, &dataType, &extra); err != nil {
			return nil, fmt.Errorf("failed to scan column info: %w", err)
		}

		schema[colName] = &ColumnInfo{
			Name:       colName,
			IsKey:      colKey != "",
			IsNullable: isNullable == "YES",
			DataType:   dataType,
			IsAutoInc:  strings.Contains(strings.ToUpper(extra), "AUTO_INCREMENT"),
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	if len(schema) == 0 {
		return nil, fmt.Errorf("table %s not found or has no columns", d.sinkTable)
	}

	d.tableSchema = schema
	return d.tableSchema, nil
}

// AddOutputData - Write data to d.sinkTable
func (d *DorisSinkOperator) AddOutputData(data map[string]any) error {
	db, err := d.getDB()
	if err != nil {
		return err
	}

	if len(data) == 0 {
		return fmt.Errorf("empty data")
	}

	// Get all column information of table
	tableSchema, err := d.getTableSchema()
	if err != nil {
		// If unable to get table schema, fall back to inserting only provided columns
		klog.InfoS("Failed to get table schema, using provided columns only", "error", err)
		return d.insertWithProvidedColumns(data)
	}

	// Build INSERT statement
	// Note: Doris doesn't support prepared statements, need to concatenate values directly
	columns := make([]string, 0)
	values := make([]string, 0)

	// Iterate all columns of table, process in order
	for colName, colInfo := range tableSchema {
		// Skip auto-increment fields
		if colInfo.IsAutoInc {
			klog.InfoS("Skipping auto increment column", "column", colName)
			continue
		}
		if colName == constant.RowNum {
			continue
		}

		if val, exists := data[colName]; exists {
			// Column exists in data, use provided value
			columns = append(columns, colName)
			values = append(values, formatValue(val))
		} else if colInfo.IsKey {
			// Key column must be provided, if not in data, use default value
			columns = append(columns, colName)
			values = append(values, getDefaultValueForType(colInfo.DataType))
			klog.InfoS("Using default value for missing key column", "column", colName, "type", colInfo.DataType)
		}
		// Non-key column not present in data, skip (Doris will use default value or NULL)
	}

	if len(columns) == 0 {
		return fmt.Errorf("no valid columns to insert")
	}

	sqlStr := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES (%s)",
		d.sinkTable,
		strings.Join(columns, ", "),
		strings.Join(values, ", "),
	)

	_, err = db.Exec(sqlStr)
	if err != nil {
		klog.ErrorS(err, "Failed to insert output data", "sql", sqlStr)
		return fmt.Errorf("failed to insert output data: %w", err)
	}

	return nil
}

// getDefaultValueForType - Return default value based on data type
func getDefaultValueForType(dataType string) string {
	dataType = strings.ToUpper(dataType)

	// Integer types
	if strings.Contains(dataType, "INT") || strings.Contains(dataType, "BIGINT") ||
		strings.Contains(dataType, "SMALLINT") || strings.Contains(dataType, "TINYINT") {
		return "0"
	}

	// Float types
	if strings.Contains(dataType, "FLOAT") || strings.Contains(dataType, "DOUBLE") ||
		strings.Contains(dataType, "DECIMAL") {
		return "0"
	}

	// String types
	if strings.Contains(dataType, "CHAR") || strings.Contains(dataType, "VARCHAR") ||
		strings.Contains(dataType, "STRING") || strings.Contains(dataType, "TEXT") {
		return "''"
	}

	// Datetime types
	if strings.Contains(dataType, "DATE") || strings.Contains(dataType, "DATETIME") ||
		strings.Contains(dataType, "TIMESTAMP") {
		return "'1970-01-01 00:00:00'"
	}

	// Boolean types
	if strings.Contains(dataType, "BOOLEAN") || strings.Contains(dataType, "BOOL") {
		return "0"
	}

	// Default return 0
	return "0"
}

// insertWithProvidedColumns - Insert using only provided columns (fallback solution), exclude auto-increment fields
func (d *DorisSinkOperator) insertWithProvidedColumns(data map[string]any) error {
	db, err := d.getDB()
	if err != nil {
		return err
	}

	// Try to get table schema to identify auto-increment fields
	tableSchema, err := d.getTableSchema()
	if err != nil {
		klog.InfoS("Failed to get table schema for auto increment detection", "error", err)
		tableSchema = nil
	}

	columns := make([]string, 0, len(data))
	values := make([]string, 0, len(data))

	for col, val := range data {
		// If have table schema info, skip auto-increment fields
		if tableSchema != nil {
			if colInfo, exists := tableSchema[col]; exists && colInfo.IsAutoInc {
				klog.InfoS("Skipping auto increment column", "column", col)
				continue
			}
		}
		columns = append(columns, col)
		values = append(values, formatValue(val))
	}

	if len(columns) == 0 {
		return fmt.Errorf("no valid columns to insert after filtering auto increment fields")
	}

	sqlStr := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES (%s)",
		d.sinkTable,
		strings.Join(columns, ", "),
		strings.Join(values, ", "),
	)

	_, err = db.Exec(sqlStr)
	if err != nil {
		klog.ErrorS(err, "Failed to insert output data", "sql", sqlStr)
		return fmt.Errorf("failed to insert output data: %w", err)
	}

	return nil
}

// formatValue - Format value for SQL statement
func formatValue(val any) string {
	if val == nil {
		return "NULL"
	}

	switch v := val.(type) {
	case string:
		// Escape single quotes
		escaped := strings.ReplaceAll(v, "'", "''")
		return fmt.Sprintf("'%s'", escaped)
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", v)
	case float32, float64:
		return fmt.Sprintf("%f", v)
	case bool:
		if v {
			return "1"
		}
		return "0"
	default:
		// Other types convert to string
		str := fmt.Sprintf("%v", v)
		escaped := strings.ReplaceAll(str, "'", "''")
		return fmt.Sprintf("'%s'", escaped)
	}
}

// Close - Close database connection
func (d *DorisSinkOperator) Close() error {
	if d.db != nil {
		return d.db.Close()
	}
	return nil
}