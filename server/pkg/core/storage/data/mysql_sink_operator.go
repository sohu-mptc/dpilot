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

type MysqlSinkOperator struct {
	sink           *models.DataSource
	sinkTable      string
	db             *sql.DB
	autoIncColumns map[string]bool // Cache auto-increment field info
}

func NewMysqlSinkOperator(sink *models.DataSource, sinkTable string) *MysqlSinkOperator {
	return &MysqlSinkOperator{
		sink:           sink,
		sinkTable:      sinkTable,
		autoIncColumns: make(map[string]bool),
	}
}

// getDB - Get database connection
func (m *MysqlSinkOperator) getDB() (*sql.DB, error) {
	if m.db != nil {
		return m.db, nil
	}

	// Build MySQL connection string without specifying database
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/?charset=utf8mb4&parseTime=True&loc=Local",
		m.sink.Username, m.sink.Password, m.sink.Ip, m.sink.Port)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open mysql connection: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping mysql: %w", err)
	}

	m.db = db
	return m.db, nil
}

// getAutoIncrementColumns - Get auto-increment fields in table
func (m *MysqlSinkOperator) getAutoIncrementColumns() (map[string]bool, error) {
	if len(m.autoIncColumns) > 0 {
		return m.autoIncColumns, nil
	}

	db, err := m.getDB()
	if err != nil {
		return nil, err
	}

	// Extract database name and table name from sinkTable
	dbName := ""
	tableName := m.sinkTable
	if idx := strings.LastIndex(m.sinkTable, "."); idx != -1 {
		dbName = m.sinkTable[:idx]
		tableName = m.sinkTable[idx+1:]
	}

	if dbName == "" {
		return nil, fmt.Errorf("database name not found in sink table: %s", m.sinkTable)
	}

	// Query table column information to get auto-increment fields
	query := `SELECT COLUMN_NAME FROM INFORMATION_SCHEMA.COLUMNS
	         WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? AND EXTRA LIKE '%auto_increment%'`
	rows, err := db.Query(query, dbName, tableName)
	if err != nil {
		klog.ErrorS(err, "Failed to query auto increment columns", "table", m.sinkTable)
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]bool)
	for rows.Next() {
		var colName string
		if err := rows.Scan(&colName); err != nil {
			klog.ErrorS(err, "Failed to scan column name")
			continue
		}
		result[colName] = true
	}

	m.autoIncColumns = result
	klog.InfoS("Auto increment columns loaded", "table", m.sinkTable, "columns", result)
	return result, nil
}

// AddOutputData - Write data to m.transform.SinkTable
func (m *MysqlSinkOperator) AddOutputData(data map[string]any) error {
	db, err := m.getDB()
	if err != nil {
		return err
	}

	if len(data) == 0 {
		return fmt.Errorf("empty data")
	}

	// Get auto-increment field info
	autoIncCols, err := m.getAutoIncrementColumns()
	if err != nil {
		klog.ErrorS(err, "Failed to get auto increment columns, will proceed without filtering")
		autoIncCols = make(map[string]bool)
	}

	// Build INSERT statement, exclude auto-increment fields
	columns := make([]string, 0, len(data))
	placeholders := make([]string, 0, len(data))
	values := make([]interface{}, 0, len(data))

	for col, val := range data {
		// Skip auto-increment fields
		if autoIncCols[col] {
			klog.InfoS("Skipping auto increment column", "column", col)
			continue
		}
		if col == constant.RowNum {
			continue
		}
		columns = append(columns, col)
		placeholders = append(placeholders, "?")
		values = append(values, val)
	}

	if len(columns) == 0 {
		return fmt.Errorf("no columns to insert after filtering auto increment fields")
	}

	sqlStr := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES (%s)",
		m.sinkTable,
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "),
	)

	_, err = db.Exec(sqlStr, values...)
	if err != nil {
		klog.ErrorS(err, "Failed to insert output data", "sql", sqlStr)
		return fmt.Errorf("failed to insert output data: %w", err)
	}

	return nil
}

// Close - Close database connection
func (m *MysqlSinkOperator) Close() error {
	if m.db != nil {
		return m.db.Close()
	}
	return nil
}