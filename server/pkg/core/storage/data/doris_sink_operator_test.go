package data

import (
	"database/sql"
	"testing"

	"github.com/sohu-mptc/dpilot/server/pkg/core/models"
)

// Doris connection configuration
const (
	testDorisIP       = "10.23.250.85"
	testDorisPort     = 9030
	testDorisUsername = "mediaai_rw"
	testDorisPassword = "aiKimFPw1Qz1RTJw"
	testDorisDB       = "test_doris"
)

func TestNewDorisSinkOperator(t *testing.T) {
	sink := &models.DataSource{
		Type:     "doris",
		Ip:       testDorisIP,
		Port:     testDorisPort,
		Username: testDorisUsername,
		Password: testDorisPassword,
	}

	operator := NewDorisSinkOperator(sink, testDorisDB+".test_table")
	if operator == nil {
		t.Fatal("NewDorisSinkOperator returned nil")
	}

	if operator.sink != sink {
		t.Error("sink not set correctly")
	}

	if operator.sinkTable != testDorisDB+".test_table" {
		t.Error("sinkTable not set correctly")
	}
}

func TestDorisSinkOperator_GetDB(t *testing.T) {
	sink := &models.DataSource{
		Type:     "doris",
		Ip:       testDorisIP,
		Port:     testDorisPort,
		Username: testDorisUsername,
		Password: testDorisPassword,
	}

	operator := NewDorisSinkOperator(sink, testDorisDB+".test_table")
	defer operator.Close()

	// Test getting database connection
	db, err := operator.getDB()
	if err != nil {
		t.Fatalf("Failed to get DB connection: %v", err)
	}

	if db == nil {
		t.Fatal("DB connection is nil")
	}

	// Test if connection is available
	err = db.Ping()
	if err != nil {
		t.Fatalf("Failed to ping Doris: %v", err)
	}

	// Test connection reuse
	db2, err := operator.getDB()
	if err != nil {
		t.Fatalf("Failed to get DB connection second time: %v", err)
	}

	if db != db2 {
		t.Error("DB connection should be reused")
	}
}

func TestDorisSinkOperator_AddOutputData(t *testing.T) {
	sink := &models.DataSource{
		Type:     "doris",
		Ip:       testDorisIP,
		Port:     testDorisPort,
		Username: testDorisUsername,
		Password: testDorisPassword,
	}

	tableName := testDorisDB + ".test_output_data"
	operator := NewDorisSinkOperator(sink, tableName)
	defer operator.Close()

	// Get database connection to create test table
	db, err := operator.getDB()
	if err != nil {
		t.Fatalf("Failed to get DB connection: %v", err)
	}

	// Create test database (if not exists)
	_, err = db.Exec("CREATE DATABASE IF NOT EXISTS " + testDorisDB)
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	// Switch to test database
	_, err = db.Exec("USE " + testDorisDB)
	if err != nil {
		t.Fatalf("Failed to use test database: %v", err)
	}

	// Delete test table (if exists)
	_, err = db.Exec("DROP TABLE IF EXISTS test_output_data")
	if err != nil {
		t.Fatalf("Failed to drop test table: %v", err)
	}

	// Create test table
	createTableSQL := `
		CREATE TABLE test_output_data (
			id INT,
			name VARCHAR(100),
			age INT
		) DUPLICATE KEY(id)
		DISTRIBUTED BY HASH(id) BUCKETS 1
		PROPERTIES ("replication_num" = "1")
	`
	_, err = db.Exec(createTableSQL)
	if err != nil {
		t.Fatalf("Failed to create test table: %v", err)
	}

	// Test inserting data
	testData := map[string]any{
		"id":   1,
		"name": "test_user",
		"age":  25,
	}

	err = operator.AddOutputData(testData)
	if err != nil {
		t.Fatalf("Failed to add output data: %v", err)
	}

	// Verify data inserted successfully
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM test_output_data WHERE id = 1").Scan(&count)
	if err != nil {
		t.Fatalf("Failed to query inserted data: %v", err)
	}

	if count != 1 {
		t.Errorf("Expected 1 row, got %d", count)
	}

	// Verify inserted data content
	var id, age int
	var name string
	err = db.QueryRow("SELECT id, name, age FROM test_output_data WHERE id = 1").Scan(&id, &name, &age)
	if err != nil {
		t.Fatalf("Failed to query data details: %v", err)
	}

	if id != 1 || name != "test_user" || age != 25 {
		t.Errorf("Data mismatch: got id=%d, name=%s, age=%d", id, name, age)
	}

	// Clean up test table
	_, err = db.Exec("DROP TABLE IF EXISTS test_output_data")
	if err != nil {
		t.Logf("Warning: Failed to drop test table: %v", err)
	}
}

func TestDorisSinkOperator_AddOutputData_EmptyData(t *testing.T) {
	sink := &models.DataSource{
		Type:     "doris",
		Ip:       testDorisIP,
		Port:     testDorisPort,
		Username: testDorisUsername,
		Password: testDorisPassword,
	}

	operator := NewDorisSinkOperator(sink, testDorisDB+".test_table")
	defer operator.Close()

	// Test empty data
	err := operator.AddOutputData(map[string]any{})
	if err == nil {
		t.Error("Expected error for empty data, got nil")
	}
}

func TestDorisSinkOperator_AddOutputData_WithMissingColumns(t *testing.T) {
	sink := &models.DataSource{
		Type:     "doris",
		Ip:       testDorisIP,
		Port:     testDorisPort,
		Username: testDorisUsername,
		Password: testDorisPassword,
	}

	tableName := testDorisDB + ".test_output_missing_cols"
	operator := NewDorisSinkOperator(sink, tableName)
	defer operator.Close()

	// Get database connection to create test table
	db, err := operator.getDB()
	if err != nil {
		t.Fatalf("Failed to get DB connection: %v", err)
	}

	// Create test database (if not exists)
	_, err = db.Exec("CREATE DATABASE IF NOT EXISTS " + testDorisDB)
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	// Switch to test database
	_, err = db.Exec("USE " + testDorisDB)
	if err != nil {
		t.Fatalf("Failed to use test database: %v", err)
	}

	// Delete test table (if exists)
	_, err = db.Exec("DROP TABLE IF EXISTS test_output_missing_cols")
	if err != nil {
		t.Fatalf("Failed to drop test table: %v", err)
	}

	// Create test table, id field must be explicitly specified
	createTableSQL := `
		CREATE TABLE test_output_missing_cols (
			id INT,
			name VARCHAR(100),
			age INT
		) DUPLICATE KEY(id)
		DISTRIBUTED BY HASH(id) BUCKETS 1
		PROPERTIES ("replication_num" = "1")
	`
	_, err = db.Exec(createTableSQL)
	if err != nil {
		t.Fatalf("Failed to create test table: %v", err)
	}

	// Test inserting data,but don't include id field (using DEFAULT will make Doris use default value or NULL)
	testData := map[string]any{
		"name": "test_user",
		"age":  25,
	}

	err = operator.AddOutputData(testData)
	if err != nil {
		t.Fatalf("Failed to add output data with missing columns: %v", err)
	}

	// Verify data inserted successfully (id should be NULL or default value)
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM test_output_missing_cols WHERE name = 'test_user'").Scan(&count)
	if err != nil {
		t.Fatalf("Failed to query inserted data: %v", err)
	}

	if count != 1 {
		t.Errorf("Expected 1 row, got %d", count)
	}

	// Verify id field (should be NULL)
	var id sql.NullInt64
	var name string
	var age int
	err = db.QueryRow("SELECT id, name, age FROM test_output_missing_cols WHERE name = 'test_user'").Scan(&id, &name, &age)
	if err != nil {
		t.Fatalf("Failed to query data details: %v", err)
	}

	if name != "test_user" || age != 25 {
		t.Errorf("Data mismatch: got name=%s, age=%d", name, age)
	}

	t.Logf("Inserted data with id=%v (NULL=%v), name=%s, age=%d", id.Int64, !id.Valid, name, age)

	// Clean up test table
	_, err = db.Exec("DROP TABLE IF EXISTS test_output_missing_cols")
	if err != nil {
		t.Logf("Warning: Failed to drop test table: %v", err)
	}
}

func TestDorisSinkOperator_Close(t *testing.T) {
	sink := &models.DataSource{
		Type:     "doris",
		Ip:       testDorisIP,
		Port:     testDorisPort,
		Username: testDorisUsername,
		Password: testDorisPassword,
	}

	operator := NewDorisSinkOperator(sink, testDorisDB+".test_table")

	// Close without connection
	err := operator.Close()
	if err != nil {
		t.Errorf("Close should not return error when no connection: %v", err)
	}

	// Close after establishing connection
	_, err = operator.getDB()
	if err != nil {
		t.Fatalf("Failed to get DB connection: %v", err)
	}

	err = operator.Close()
	if err != nil {
		t.Errorf("Failed to close connection: %v", err)
	}
}