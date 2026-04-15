package data

import (
	"fmt"
	"testing"

	"github.com/sohu-mptc/dpilot/server/pkg/core/models"
)

// Doris connection configuration
const (
	testDorisSourceIP       = "10.23.250.85"
	testDorisSourcePort     = 9030
	testDorisSourceUsername = "mediaai_rw"
	testDorisSourcePassword = "aiKimFPw1Qz1RTJw"
	testDorisSourceDB       = "test_doris"
)

func TestNewDorisSourceOperator(t *testing.T) {
	source := &models.DataSource{
		Type:     "doris",
		Ip:       testDorisSourceIP,
		Port:     testDorisSourcePort,
		Username: testDorisSourceUsername,
		Password: testDorisSourcePassword,
	}

	transform := &models.Transform{
		SourceTable:      testDorisSourceDB + ".test_source_table",
		SinkTable:        testDorisSourceDB + ".test_sink_table",
		Projection:       "id, name, age",
		IncrementalField: "id",
		IncrementalOrder: "ASC",
	}

	operator := NewDorisSourceOperator(source, transform)
	if operator == nil {
		t.Fatal("NewDorisSourceOperator returned nil")
	}

	if operator.source != source {
		t.Error("source not set correctly")
	}

	if operator.transform != transform {
		t.Error("transform not set correctly")
	}
}

func TestDorisSourceOperator_GetDB(t *testing.T) {
	source := &models.DataSource{
		Type:     "doris",
		Ip:       testDorisSourceIP,
		Port:     testDorisSourcePort,
		Username: testDorisSourceUsername,
		Password: testDorisSourcePassword,
	}

	transform := &models.Transform{
		SourceTable: testDorisSourceDB + ".test_source_table",
	}

	operator := NewDorisSourceOperator(source, transform)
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

func TestDorisSourceOperator_HashString(t *testing.T) {
	source := &models.DataSource{
		Type: "doris",
	}
	transform := &models.Transform{
		SourceTable: "test_table",
	}

	operator := NewDorisSourceOperator(source, transform)

	hash1 := operator.hashString("test")
	hash2 := operator.hashString("test")
	hash3 := operator.hashString("different")

	if hash1 != hash2 {
		t.Error("Same string should produce same hash")
	}

	if hash1 == hash3 {
		t.Error("Different strings should produce different hashes")
	}
}

func TestDorisSourceOperator_ContainsField(t *testing.T) {
	source := &models.DataSource{
		Type: "doris",
	}
	transform := &models.Transform{
		SourceTable: "test_table",
	}

	operator := NewDorisSourceOperator(source, transform)

	tests := []struct {
		name       string
		selectStat string
		field      string
		expected   bool
	}{
		{
			name:       "simple field",
			selectStat: "id, name, age",
			field:      "name",
			expected:   true,
		},
		{
			name:       "field not exists",
			selectStat: "id, name, age",
			field:      "email",
			expected:   false,
		},
		{
			name:       "wildcard",
			selectStat: "*",
			field:      "any_field",
			expected:   true,
		},
		{
			name:       "field with alias",
			selectStat: "id, name AS user_name, age",
			field:      "name",
			expected:   true,
		},
		{
			name:       "field with table prefix",
			selectStat: "t.id, t.name, t.age",
			field:      "name",
			expected:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := operator.containsField(tt.selectStat, tt.field)
			if result != tt.expected {
				t.Errorf("containsField(%q, %q) = %v, expected %v",
					tt.selectStat, tt.field, result, tt.expected)
			}
		})
	}
}

func TestDorisSourceOperator_GetInputDatas_WithIncrementalField(t *testing.T) {
	source := &models.DataSource{
		Type:     "doris",
		Ip:       testDorisSourceIP,
		Port:     testDorisSourcePort,
		Username: testDorisSourceUsername,
		Password: testDorisSourcePassword,
	}

	tableName := "test_source_incremental"
	transform := &models.Transform{
		SourceTable:      testDorisSourceDB + "." + tableName,
		SinkTable:        testDorisSourceDB + ".test_sink_table",
		Projection:       "name, age",
		IncrementalField: "id",
		IncrementalOrder: "ASC",
	}

	operator := NewDorisSourceOperator(source, transform)
	defer operator.Close()

	// Get database connection to create test table
	db, err := operator.getDB()
	if err != nil {
		t.Fatalf("Failed to get DB connection: %v", err)
	}

	// Create test database (if not exists)
	_, err = db.Exec("CREATE DATABASE IF NOT EXISTS " + testDorisSourceDB)
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	// Switch to test database
	_, err = db.Exec("USE " + testDorisSourceDB)
	if err != nil {
		t.Fatalf("Failed to use test database: %v", err)
	}

	// Delete test table (if exists)
	_, err = db.Exec("DROP TABLE IF EXISTS " + tableName)
	if err != nil {
		t.Fatalf("Failed to drop test table: %v", err)
	}

	// Create test table
	createTableSQL := `
		CREATE TABLE ` + tableName + ` (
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

	// Insert test data
	testData := []struct {
		id   int
		name string
		age  int
	}{
		{1, "Alice", 25},
		{2, "Bob", 30},
		{3, "Charlie", 35},
		{4, "David", 40},
		{5, "Eve", 45},
	}

	for _, data := range testData {
		insertSQL := "INSERT INTO " + tableName + " (id, name, age) VALUES (" +
			fmt.Sprintf("%d, '%s', %d", data.id, data.name, data.age) + ")"
		_, err = db.Exec(insertSQL)
		if err != nil {
			t.Fatalf("Failed to insert test data: %v", err)
		}
	}

	// Test getting data (starting from id > 0, limit 3 records)
	inputDatas, err := operator.GetInputDatas(0, 3)
	if err != nil {
		t.Fatalf("Failed to get input datas: %v", err)
	}

	if len(inputDatas) != 3 {
		t.Errorf("Expected 3 records, got %d", len(inputDatas))
	}

	// Verify first record
	if len(inputDatas) > 0 {
		firstData := inputDatas[0]
		if firstData.Id != 1 {
			t.Errorf("Expected first record id=1, got %d", firstData.Id)
		}
		if firstData.Data["name"] != "Alice" {
			t.Errorf("Expected first record name=Alice, got %v", firstData.Data["name"])
		}
	}

	// Test incremental fetch (starting from id > 2)
	inputDatas2, err := operator.GetInputDatas(2, 2)
	if err != nil {
		t.Fatalf("Failed to get incremental input datas: %v", err)
	}

	if len(inputDatas2) != 2 {
		t.Errorf("Expected 2 records, got %d", len(inputDatas2))
	}

	// Verify first incremental record should be id=3
	if len(inputDatas2) > 0 {
		firstIncrementalData := inputDatas2[0]
		if firstIncrementalData.Id != 3 {
			t.Errorf("Expected first incremental record id=3, got %d", firstIncrementalData.Id)
		}
	}

	// Clean up test table
	_, err = db.Exec("DROP TABLE IF EXISTS " + tableName)
	if err != nil {
		t.Logf("Warning: Failed to drop test table: %v", err)
	}
}

func TestDorisSourceOperator_GetInputDatas_WithFilter(t *testing.T) {
	source := &models.DataSource{
		Type:     "doris",
		Ip:       testDorisSourceIP,
		Port:     testDorisSourcePort,
		Username: testDorisSourceUsername,
		Password: testDorisSourcePassword,
	}

	tableName := "test_source_filter"
	transform := &models.Transform{
		SourceTable:      testDorisSourceDB + "." + tableName,
		SinkTable:        testDorisSourceDB + ".test_sink_table",
		Projection:       "name, age",
		IncrementalField: "id",
		IncrementalOrder: "ASC",
		Filter:           "age >= 30",
	}

	operator := NewDorisSourceOperator(source, transform)
	defer operator.Close()

	// Get database connection to create test table
	db, err := operator.getDB()
	if err != nil {
		t.Fatalf("Failed to get DB connection: %v", err)
	}

	// Create test database (if not exists)
	_, err = db.Exec("CREATE DATABASE IF NOT EXISTS " + testDorisSourceDB)
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	// Switch to test database
	_, err = db.Exec("USE " + testDorisSourceDB)
	if err != nil {
		t.Fatalf("Failed to use test database: %v", err)
	}

	// Delete test table (if exists)
	_, err = db.Exec("DROP TABLE IF EXISTS " + tableName)
	if err != nil {
		t.Fatalf("Failed to drop test table: %v", err)
	}

	// Create test table
	createTableSQL := `
		CREATE TABLE ` + tableName + ` (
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

	// Insert test data
	testData := []struct {
		id   int
		name string
		age  int
	}{
		{1, "Alice", 25},
		{2, "Bob", 30},
		{3, "Charlie", 35},
		{4, "David", 20},
	}

	for _, data := range testData {
		insertSQL := "INSERT INTO " + tableName + " (id, name, age) VALUES (" +
			fmt.Sprintf("%d, '%s', %d", data.id, data.name, data.age) + ")"
		_, err = db.Exec(insertSQL)
		if err != nil {
			t.Fatalf("Failed to insert test data: %v", err)
		}
	}

	// Test getting data (should only return records with age >= 30)
	inputDatas, err := operator.GetInputDatas(0, 10)
	if err != nil {
		t.Fatalf("Failed to get input datas: %v", err)
	}

	// Should only have 2 records (Bob and Charlie)
	if len(inputDatas) != 2 {
		t.Errorf("Expected 2 records with age >= 30, got %d", len(inputDatas))
	}

	// Verify all returned records satisfy filter condition
	for _, data := range inputDatas {
		ageVal := data.Data["age"]
		var age int64

		// Handle different types
		switch v := ageVal.(type) {
		case int64:
			age = v
		case int:
			age = int64(v)
		case string:
			// Convert string to integer
			var parsedAge int
			_, err := fmt.Sscanf(v, "%d", &parsedAge)
			if err != nil {
				t.Errorf("Failed to parse age from string: %v", err)
				continue
			}
			age = int64(parsedAge)
		default:
			t.Errorf("Age field has unexpected type: %T", ageVal)
			continue
		}

		if age < 30 {
			t.Errorf("Record with age=%d should be filtered out", age)
		}
	}

	// Clean up test table
	_, err = db.Exec("DROP TABLE IF EXISTS " + tableName)
	if err != nil {
		t.Logf("Warning: Failed to drop test table: %v", err)
	}
}

func TestDorisSourceOperator_Close(t *testing.T) {
	source := &models.DataSource{
		Type:     "doris",
		Ip:       testDorisSourceIP,
		Port:     testDorisSourcePort,
		Username: testDorisSourceUsername,
		Password: testDorisSourcePassword,
	}

	transform := &models.Transform{
		SourceTable: testDorisSourceDB + ".test_table",
	}

	operator := NewDorisSourceOperator(source, transform)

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