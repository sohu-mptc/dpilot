package data

import (
	"database/sql"
	"fmt"
	"testing"

	_ "github.com/go-sql-driver/mysql"
	"github.com/sohu-mptc/dpilot/server/pkg/core/models"
)

// Test configuration
var (
	testMysqlSink = &models.DataSource{
		Type:     "mysql",
		Ip:       "127.0.0.1",
		Port:     3306,
		Username: "root",
		Password: "root123",
	}

	testSinkTable = "test_db.test_sink"
)

// setupMysqlSinkTestDB - Create test database and tables
func setupMysqlSinkTestDB(t *testing.T) *sql.DB {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/?charset=utf8mb4&parseTime=True&loc=Local",
		testMysqlSink.Username, testMysqlSink.Password, testMysqlSink.Ip, testMysqlSink.Port)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Skipf("无法连接到 MySQL: %v (跳过测试)", err)
		return nil
	}

	if err := db.Ping(); err != nil {
		t.Skipf("无法 ping MySQL: %v (跳过测试)", err)
		db.Close()
		return nil
	}

	// Create test database
	_, err = db.Exec("CREATE DATABASE IF NOT EXISTS test_db")
	if err != nil {
		t.Fatalf("Create test database失败: %v", err)
	}

	// Use test database
	_, err = db.Exec("USE test_db")
	if err != nil {
		t.Fatalf("Switch to test database失败: %v", err)
	}

	// Create target table
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS test_sink (
			id INT,
			name VARCHAR(100),
			score INT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		t.Fatalf("创建目标表失败: %v", err)
	}

	// Empty table data
	_, _ = db.Exec("TRUNCATE TABLE test_sink")

	return db
}

// cleanupMysqlSinkTestDB - Clean up test database
func cleanupMysqlSinkTestDB(t *testing.T, db *sql.DB) {
	if db == nil {
		return
	}

	// Empty test table
	_, _ = db.Exec("TRUNCATE TABLE test_sink")

	db.Close()
}

// TestNewMysqlSinkOperator - Test creating MysqlSinkOperator
func TestNewMysqlSinkOperator(t *testing.T) {
	operator := NewMysqlSinkOperator(testMysqlSink, testSinkTable)

	if operator == nil {
		t.Fatal("NewMysqlSinkOperator 返回 nil")
	}

	if operator.sink != testMysqlSink {
		t.Error("sink 未正确设置")
	}

	if operator.sinkTable != testSinkTable {
		t.Error("sinkTable 未正确设置")
	}
}

// TestMysqlSinkOperator_GetDB - Test database connection
func TestMysqlSinkOperator_GetDB(t *testing.T) {
	db := setupMysqlSinkTestDB(t)
	if db == nil {
		return
	}
	defer cleanupMysqlSinkTestDB(t, db)

	operator := NewMysqlSinkOperator(testMysqlSink, testSinkTable)
	defer operator.Close()

	conn, err := operator.getDB()
	if err != nil {
		t.Fatalf("getDB 失败: %v", err)
	}

	if conn == nil {
		t.Fatal("getDB 返回 nil")
	}

	// Test if connection is available
	if err := conn.Ping(); err != nil {
		t.Errorf("数据库连接不可用: %v", err)
	}

	// Test connection cache
	conn2, err := operator.getDB()
	if err != nil {
		t.Fatalf("第二次 getDB 失败: %v", err)
	}

	if conn != conn2 {
		t.Error("getDB 未正确缓存连接")
	}
}

// TestMysqlSinkOperator_AddOutputData - Test writing data
func TestMysqlSinkOperator_AddOutputData(t *testing.T) {
	db := setupMysqlSinkTestDB(t)
	if db == nil {
		return
	}
	defer cleanupMysqlSinkTestDB(t, db)

	operator := NewMysqlSinkOperator(testMysqlSink, testSinkTable)
	defer operator.Close()

	// Prepare test data
	testData := map[string]any{
		"id":    100,
		"name":  "test_user",
		"score": 95,
	}

	// Write data
	err := operator.AddOutputData(testData)
	if err != nil {
		t.Fatalf("AddOutputData 失败: %v", err)
	}

	// Verify data has been written
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM test_sink WHERE id = 100").Scan(&count)
	if err != nil {
		t.Fatalf("查询写入数据失败: %v", err)
	}

	if count != 1 {
		t.Errorf("数据未正确写入: 期望 1 条, 实际 %d 条", count)
	}

	// Verify data content
	var id, score int
	var name string
	err = db.QueryRow("SELECT id, name, score FROM test_sink WHERE id = 100").Scan(&id, &name, &score)
	if err != nil {
		t.Fatalf("读取写入数据失败: %v", err)
	}

	if id != 100 {
		t.Errorf("id 不匹配: 期望 100, 实际 %d", id)
	}

	if name != "test_user" {
		t.Errorf("name 不匹配: 期望 test_user, 实际 %s", name)
	}

	if score != 95 {
		t.Errorf("score 不匹配: 期望 95, 实际 %d", score)
	}

	t.Logf("成功写入并验证数据: id=%d, name=%s, score=%d", id, name, score)
}

// TestMysqlSinkOperator_AddOutputData_EmptyData - Test writing empty data
func TestMysqlSinkOperator_AddOutputData_EmptyData(t *testing.T) {
	db := setupMysqlSinkTestDB(t)
	if db == nil {
		return
	}
	defer cleanupMysqlSinkTestDB(t, db)

	operator := NewMysqlSinkOperator(testMysqlSink, testSinkTable)
	defer operator.Close()

	// Try to write empty data
	err := operator.AddOutputData(map[string]any{})
	if err == nil {
		t.Error("写入空数据应该返回错误")
	}
}

// TestMysqlSinkOperator_AddOutputData_Multiple - Test batch writing data
func TestMysqlSinkOperator_AddOutputData_Multiple(t *testing.T) {
	db := setupMysqlSinkTestDB(t)
	if db == nil {
		return
	}
	defer cleanupMysqlSinkTestDB(t, db)

	operator := NewMysqlSinkOperator(testMysqlSink, testSinkTable)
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
			t.Fatalf("写入第 %d 条数据失败: %v", i, err)
		}
	}

	// Verify total data count
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM test_sink").Scan(&count)
	if err != nil {
		t.Fatalf("查询数据总数失败: %v", err)
	}

	if count != 10 {
		t.Errorf("数据总数不正确: 期望 10, 实际 %d", count)
	}

	t.Logf("成功写入 %d 条数据", count)
}

// TestMysqlSinkOperator_Close - Test Close connection
func TestMysqlSinkOperator_Close(t *testing.T) {
	db := setupMysqlSinkTestDB(t)
	if db == nil {
		return
	}
	defer cleanupMysqlSinkTestDB(t, db)

	operator := NewMysqlSinkOperator(testMysqlSink, testSinkTable)

	// Establish connection first
	_, err := operator.getDB()
	if err != nil {
		t.Fatalf("getDB 失败: %v", err)
	}

	// Close connection
	err = operator.Close()
	if err != nil {
		t.Errorf("Close 失败: %v", err)
	}

	// Verify connection closed
	if operator.db != nil {
		err = operator.db.Ping()
		if err == nil {
			t.Error("连接未正确关闭")
		}
	}
}

// BenchmarkMysqlSinkOperator_AddOutputData - Performance test
func BenchmarkMysqlSinkOperator_AddOutputData(b *testing.B) {
	t := &testing.T{}
	db := setupMysqlSinkTestDB(t)
	if db == nil {
		b.Skip("无法连接到数据库")
		return
	}
	defer cleanupMysqlSinkTestDB(t, db)

	operator := NewMysqlSinkOperator(testMysqlSink, testSinkTable)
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
			b.Fatalf("AddOutputData 失败: %v", err)
		}
	}
}