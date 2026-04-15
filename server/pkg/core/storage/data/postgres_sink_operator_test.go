package data

import (
	"database/sql"
	"fmt"
	"testing"

	_ "github.com/lib/pq"
	"github.com/sohu-mptc/dpilot/server/pkg/core/models"
)

// testconfiguration
// sinkTable format is "database.table", getDB() will parse database name and table name from it
var (
	testPostgresSink = &models.DataSource{
		Type:     "postgres",
		Ip:       "127.0.0.1",
		Port:     5432,
		Username: "postgres",
		Password: "root123",
	}

	// format: database.table，postgres is the database name,test_sink is the table name
	// getDB() will parse dbName="postgres", tableName="test_sink"
	testPostgresSinkTable = "postgres.test_sink"
)

// setupPostgresSinkTestDB - Create test database and tables
func setupPostgresSinkTestDB(t *testing.T) *sql.DB {
	// using postgres as database name
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=postgres sslmode=disable",
		testPostgresSink.Ip, testPostgresSink.Port, testPostgresSink.Username, testPostgresSink.Password)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Skipf("cannot connect to PostgreSQL: %v (skipping test)", err)
		return nil
	}

	if err := db.Ping(); err != nil {
		t.Skipf("cannot ping PostgreSQL: %v (skipping test)", err)
		db.Close()
		return nil
	}

	// create sink table
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS test_sink (
			id INTEGER,
			name VARCHAR(100),
			score INTEGER,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		t.Fatalf("create sink tablefailed: %v", err)
	}

	// Empty table data
	_, _ = db.Exec("TRUNCATE TABLE test_sink")

	return db
}

// cleanupPostgresSinkTestDB - clean up test database
func cleanupPostgresSinkTestDB(t *testing.T, db *sql.DB) {
	if db == nil {
		return
	}

	// Empty test table
	_, _ = db.Exec("TRUNCATE TABLE test_sink")

	db.Close()
}

// TestNewPostgresSinkOperator - test creating PostgresSinkOperator
func TestNewPostgresSinkOperator(t *testing.T) {
	operator := NewPostgresSinkOperator(testPostgresSink, testPostgresSinkTable)

	if operator == nil {
		t.Fatal("NewPostgresSinkOperator returned nil")
	}

	if operator.sink != testPostgresSink {
		t.Error("sink not set correctly")
	}

	if operator.sinkTable != testPostgresSinkTable {
		t.Error("sinkTable not set correctly")
	}
}

// TestPostgresSinkOperator_GetDB - test database connection
func TestPostgresSinkOperator_GetDB(t *testing.T) {
	db := setupPostgresSinkTestDB(t)
	if db == nil {
		return
	}
	defer cleanupPostgresSinkTestDB(t, db)

	operator := NewPostgresSinkOperator(testPostgresSink, testPostgresSinkTable)
	defer operator.Close()

	conn, err := operator.getDB()
	if err != nil {
		t.Fatalf("getDB failed: %v", err)
	}

	if conn == nil {
		t.Fatal("getDB returned nil")
	}

	// Test if connection is available
	if err := conn.Ping(); err != nil {
		t.Errorf("数据库连接不可用: %v", err)
	}

	// Test connection cache
	conn2, err := operator.getDB()
	if err != nil {
		t.Fatalf("second getDB failed: %v", err)
	}

	if conn != conn2 {
		t.Error("getDB did not cache connection correctly")
	}
}

// TestPostgresSinkOperator_AddOutputData - test writing data
func TestPostgresSinkOperator_AddOutputData(t *testing.T) {
	db := setupPostgresSinkTestDB(t)
	if db == nil {
		return
	}
	defer cleanupPostgresSinkTestDB(t, db)

	operator := NewPostgresSinkOperator(testPostgresSink, testPostgresSinkTable)
	defer operator.Close()

	// prepare test data
	testData := map[string]any{
		"id":    100,
		"name":  "test_user",
		"score": 95,
	}

	// write data
	err := operator.AddOutputData(testData)
	if err != nil {
		t.Fatalf("AddOutputData failed: %v", err)
	}

	// verify data has been written
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM test_sink WHERE id = 100").Scan(&count)
	if err != nil {
		t.Fatalf("query written data failed: %v", err)
	}

	if count != 1 {
		t.Errorf("data not written correctly: expected 1 records, 实际 %d records", count)
	}

	// Verify data content
	var id, score int
	var name string
	err = db.QueryRow("SELECT id, name, score FROM test_sink WHERE id = 100").Scan(&id, &name, &score)
	if err != nil {
		t.Fatalf("read written data failed: %v", err)
	}

	if id != 100 {
		t.Errorf("id 不匹配: expected 100, 实际 %d", id)
	}

	if name != "test_user" {
		t.Errorf("name 不匹配: expected test_user, 实际 %s", name)
	}

	if score != 95 {
		t.Errorf("score 不匹配: expected 95, 实际 %d", score)
	}

	t.Logf("成功写入并验证数据: id=%d, name=%s, score=%d", id, name, score)
}

// TestPostgresSinkOperator_AddOutputData_EmptyData - Test writing empty data
func TestPostgresSinkOperator_AddOutputData_EmptyData(t *testing.T) {
	db := setupPostgresSinkTestDB(t)
	if db == nil {
		return
	}
	defer cleanupPostgresSinkTestDB(t, db)

	operator := NewPostgresSinkOperator(testPostgresSink, testPostgresSinkTable)
	defer operator.Close()

	// Try to write empty data
	err := operator.AddOutputData(map[string]any{})
	if err == nil {
		t.Error("写入空数据应该返回错误")
	}
}

// TestPostgresSinkOperator_AddOutputData_Multiple - Test batch writing data
func TestPostgresSinkOperator_AddOutputData_Multiple(t *testing.T) {
	db := setupPostgresSinkTestDB(t)
	if db == nil {
		return
	}
	defer cleanupPostgresSinkTestDB(t, db)

	operator := NewPostgresSinkOperator(testPostgresSink, testPostgresSinkTable)
	defer operator.Close()

	// Write multiple records
	for i := 1; i <= 10; i++ {
		testData := map[string]any{
			"id":    i,
			"name":  fmt.Sprintf("user_%d", i),
			"score": 60 + i,
		}

		err := operator.AddOutputData(testData)
		if err != nil {
			t.Fatalf("写入第 %d records数据failed: %v", i, err)
		}
	}

	// Verify total data count
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM test_sink").Scan(&count)
	if err != nil {
		t.Fatalf("查询数据总数failed: %v", err)
	}

	if count != 10 {
		t.Errorf("数据总数不正确: expected 10, 实际 %d", count)
	}

	t.Logf("成功写入 %d records数据", count)
}

// TestPostgresSinkOperator_Close - testClose connection
func TestPostgresSinkOperator_Close(t *testing.T) {
	db := setupPostgresSinkTestDB(t)
	if db == nil {
		return
	}
	defer cleanupPostgresSinkTestDB(t, db)

	operator := NewPostgresSinkOperator(testPostgresSink, testPostgresSinkTable)

	// Establish connection first
	conn, err := operator.getDB()
	if err != nil {
		t.Fatalf("getDB failed: %v", err)
	}

	// Verify connection is available
	if err := conn.Ping(); err != nil {
		t.Fatalf("连接不可用: %v", err)
	}

	// Close connection
	err = operator.Close()
	if err != nil {
		t.Errorf("Close failed: %v", err)
	}

	// Verify connection closed - ping should fail
	err = conn.Ping()
	if err == nil {
		t.Error("连接未正确关闭")
	}
}

// BenchmarkPostgresSinkOperator_AddOutputData - Performance test
func BenchmarkPostgresSinkOperator_AddOutputData(b *testing.B) {
	t := &testing.T{}
	db := setupPostgresSinkTestDB(t)
	if db == nil {
		b.Skip("cannot connect to数据库")
		return
	}
	defer cleanupPostgresSinkTestDB(t, db)

	operator := NewPostgresSinkOperator(testPostgresSink, testPostgresSinkTable)
	defer operator.Close()

	testData := map[string]any{
		"id":    1,
		"name":  "benchmark_user",
		"score": 95,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Use a different ID each time
		testData["id"] = i + 1
		err := operator.AddOutputData(testData)
		if err != nil {
			b.Fatalf("AddOutputData failed: %v", err)
		}
	}
}