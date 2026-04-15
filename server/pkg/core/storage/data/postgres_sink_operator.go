package data

import (
	"database/sql"
	"fmt"
	"strings"

	_ "github.com/lib/pq"
	"github.com/sohu-mptc/dpilot/server/pkg/core/constant"
	"github.com/sohu-mptc/dpilot/server/pkg/core/models"
	"k8s.io/klog/v2"
)

type PostgresSinkOperator struct {
	sink           *models.DataSource
	sinkTable      string
	db             *sql.DB
	autoIncColumns map[string]bool // Cache auto-increment field info
}

func NewPostgresSinkOperator(sink *models.DataSource, sinkTable string) *PostgresSinkOperator {
	return &PostgresSinkOperator{
		sink:           sink,
		sinkTable:      sinkTable,
		autoIncColumns: make(map[string]bool),
	}
}

// getDB - Get database connection
func (p *PostgresSinkOperator) getDB() (*sql.DB, error) {
	if p.db != nil {
		return p.db, nil
	}

	// Extract database name from sinkTable (format: database.table or schema.table)
	// PostgreSQL requires database name in DSN
	dbName := ""
	tableName := p.sinkTable

	if strings.Contains(p.sinkTable, ".") {
		parts := strings.SplitN(p.sinkTable, ".", 2)
		dbName = parts[0]
		tableName = parts[1]
	}

	// PostgreSQL connection string format, add database name
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s sslmode=disable",
		p.sink.Ip, p.sink.Port, p.sink.Username, p.sink.Password)

	if dbName != "" {
		dsn = fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
			p.sink.Ip, p.sink.Port, p.sink.Username, p.sink.Password, dbName)
	}

	klog.InfoS("Connecting to PostgreSQL database", "DSN", dsn)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open postgres connection: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping postgres: %w", err)
	}

	p.db = db

	// Update sinkTable to table name without database name
	p.sinkTable = tableName

	return p.db, nil
}

// getAutoIncrementColumns - Get auto-increment fields in table (SERIAL or IDENTITY in PostgreSQL)
func (p *PostgresSinkOperator) getAutoIncrementColumns() (map[string]bool, error) {
	if len(p.autoIncColumns) > 0 {
		return p.autoIncColumns, nil
	}

	db, err := p.getDB()
	if err != nil {
		return nil, err
	}

	// PostgreSQL query auto-increment fields: check if column default contains nextval
	query := `SELECT column_name FROM information_schema.columns
	         WHERE table_name = $1 AND (column_default LIKE 'nextval%' OR is_identity = 'YES')`
	rows, err := db.Query(query, p.sinkTable)
	if err != nil {
		klog.ErrorS(err, "Failed to query auto increment columns", "table", p.sinkTable)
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

	p.autoIncColumns = result
	klog.InfoS("Auto increment columns loaded", "table", p.sinkTable, "columns", result)
	return result, nil
}

// AddOutputData - Write data to p.transform.SinkTable
func (p *PostgresSinkOperator) AddOutputData(data map[string]any) error {
	db, err := p.getDB()
	if err != nil {
		return err
	}

	if len(data) == 0 {
		return fmt.Errorf("empty data")
	}

	// Get auto-increment field info
	autoIncCols, err := p.getAutoIncrementColumns()
	if err != nil {
		klog.ErrorS(err, "Failed to get auto increment columns, will proceed without filtering")
		autoIncCols = make(map[string]bool)
	}

	// Build INSERT statement, exclude auto-increment fields
	columns := make([]string, 0, len(data))
	placeholders := make([]string, 0, len(data))
	values := make([]interface{}, 0, len(data))

	idx := 1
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
		// PostgreSQL uses $1, $2, $3... as placeholders
		placeholders = append(placeholders, fmt.Sprintf("$%d", idx))
		values = append(values, val)
		idx++
	}

	if len(columns) == 0 {
		return fmt.Errorf("no columns to insert after filtering auto increment fields")
	}

	sqlStr := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES (%s)",
		p.sinkTable,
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
func (p *PostgresSinkOperator) Close() error {
	if p.db != nil {
		return p.db.Close()
	}
	return nil
}