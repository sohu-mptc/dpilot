package data

import (
	"database/sql"
	"fmt"
	"strings"
	"testing"

	_ "github.com/go-sql-driver/mysql"
	"github.com/sohu-mptc/dpilot/server/pkg/core/models"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/data/datamodel"
)

// Test configuration - from conf/job.yaml
var (
	testMysqlSource = &models.DataSource{
		Type:     "mysql",
		Ip:       "127.0.0.1",
		Port:     3306,
		Username: "root",
		Password: "root123",
	}

	testMysqlSourceTransformWithIncremental = &models.Transform{
		SourceTable:      "test_db.test_source",
		SinkTable:        "test_db.test_sink",
		Projection:       "id, name, score",
		Filter:           "score > 60",
		IncrementalField: "id",
		IncrementalOrder: "ASC",
		Description:      "test with incremental field",
	}

	testMysqlSourceTransformWithoutIncremental = &models.Transform{
		SourceTable:      "test_db.test_source",
		SinkTable:        "test_db.test_sink",
		Projection:       "id, name, score",
		Filter:           "score > 60",
		RownumOrderField: "id",
		Description:      "test without incremental field",
	}
)

// setupMysqlSourceTestDB - Create test database and tables
func setupMysqlSourceTestDB(t *testing.T) *sql.DB {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/?charset=utf8mb4&parseTime=True&loc=Local",
		testMysqlSource.Username, testMysqlSource.Password, testMysqlSource.Ip, testMysqlSource.Port)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Skipf("Cannot connect to MySQL: %v (skipping test)", err)
		return nil
	}

	if err := db.Ping(); err != nil {
		t.Skipf("Cannot ping MySQL: %v (skipping test)", err)
		db.Close()
		return nil
	}

	// Create test database
	_, err = db.Exec("CREATE DATABASE IF NOT EXISTS test_db")
	if err != nil {
		t.Fatalf("Create test database failed: %v", err)
	}

	// Use test database
	_, err = db.Exec("USE test_db")
	if err != nil {
		t.Fatalf("Switch to test database failed: %v", err)
	}

	// Create source table
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS test_source (
			id INT AUTO_INCREMENT PRIMARY KEY,
			name VARCHAR(100),
			score INT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		t.Fatalf("Create source table failed: %v", err)
	}

	// Empty table data
	_, _ = db.Exec("TRUNCATE TABLE test_source")

	// Insert test data
	for i := 1; i <= 100; i++ {
		_, err = db.Exec("INSERT INTO test_source (name, score) VALUES (?, ?)",
			fmt.Sprintf("user_%d", i), 50+i)
		if err != nil {
			t.Fatalf("Insert test data failed: %v", err)
		}
	}

	return db
}

// cleanupMysqlSourceTestDB - Clean up test database
func cleanupMysqlSourceTestDB(t *testing.T, db *sql.DB) {
	if db == nil {
		return
	}

	// Delete temp table
	rows, _ := db.Query("SHOW TABLES LIKE '%_temp_%'")
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var tableName string
			if err := rows.Scan(&tableName); err == nil {
				_, _ = db.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s", tableName))
			}
		}
	}

	// Empty test table
	_, _ = db.Exec("TRUNCATE TABLE test_source")

	db.Close()
}

// TestNewMysqlSourceOperator - Test creating MysqlSourceOperator
func TestNewMysqlSourceOperator(t *testing.T) {
	operator := NewMysqlSourceOperator(testMysqlSource, testMysqlSourceTransformWithIncremental)

	if operator == nil {
		t.Fatal("NewMysqlSourceOperator returned nil")
	}

	if operator.source != testMysqlSource {
		t.Error("source not set correctly")
	}

	if operator.transform != testMysqlSourceTransformWithIncremental {
		t.Error("transform not set correctly")
	}
}

// TestMysqlSourceOperator_GetDB - Test database connection
func TestMysqlSourceOperator_GetDB(t *testing.T) {
	db := setupMysqlSourceTestDB(t)
	if db == nil {
		return
	}
	defer cleanupMysqlSourceTestDB(t, db)

	operator := NewMysqlSourceOperator(testMysqlSource, testMysqlSourceTransformWithIncremental)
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
		t.Errorf("Database connection not available: %v", err)
	}

	// Test connection cache
	conn2, err := operator.getDB()
	if err != nil {
		t.Fatalf("Second getDB failed: %v", err)
	}

	if conn != conn2 {
		t.Error("getDB did not cache connection correctly")
	}
}

// TestMysqlSourceOperator_GetInputDatas_WithIncrementalField - Test reading data with incremental field
func TestMysqlSourceOperator_GetInputDatas_WithIncrementalField(t *testing.T) {
	db := setupMysqlSourceTestDB(t)
	if db == nil {
		return
	}
	defer cleanupMysqlSourceTestDB(t, db)

	operator := NewMysqlSourceOperator(testMysqlSource, testMysqlSourceTransformWithIncremental)
	defer operator.Close()

	// First read
	datas, err := operator.GetInputDatas(int64(0), 10)
	if err != nil {
		t.Fatalf("GetInputDatas failed: %v", err)
	}

	if len(datas) == 0 {
		t.Fatal("No data read")
	}

	if len(datas) > 10 {
		t.Errorf("Read data exceeds limit: expected <= 10, got %d", len(datas))
	}

	// Verify data content
	firstData := datas[0]
	if firstData.Id == 0 {
		t.Error("Data ID is 0")
	}

	if firstData.Data == nil {
		t.Fatal("Data Data is nil")
	}

	// Verify field exists
	if _, ok := firstData.Data["name"]; !ok {
		t.Error("Data missing name field")
	}

	if _, ok := firstData.Data["score"]; !ok {
		t.Error("Data missing score field")
	}

	// Verify filter condition (score > 60)
	score, ok := firstData.Data["score"]
	if ok {
		var scoreVal int64
		switch v := score.(type) {
		case int64:
			scoreVal = v
		case int:
			scoreVal = int64(v)
		}
		if scoreVal <= 60 {
			t.Errorf("Filter condition not applied: score = %d, expected > 60", scoreVal)
		}
	}

	// Second read - use last ID from previous
	lastId := datas[len(datas)-1].Id
	datas2, err := operator.GetInputDatas(lastId, 10)
	if err != nil {
		t.Fatalf("Second GetInputDatas failed: %v", err)
	}

	// Verify incremental read
	if len(datas2) > 0 && datas2[0].Id <= lastId {
		t.Errorf("Incremental read failed: new data ID (%d) <= last ID (%d)", datas2[0].Id, lastId)
	}

	t.Logf("First read %d records, second read %d records", len(datas), len(datas2))
}

// TestMysqlSourceOperator_GetInputDatas_WithoutIncrementalField - Test reading data using temp table
func TestMysqlSourceOperator_GetInputDatas_WithoutIncrementalField(t *testing.T) {
	db := setupMysqlSourceTestDB(t)
	if db == nil {
		return
	}
	defer cleanupMysqlSourceTestDB(t, db)

	operator := NewMysqlSourceOperator(testMysqlSource, testMysqlSourceTransformWithoutIncremental)
	defer operator.Close()

	// First read - will create temp table
	datas, err := operator.GetInputDatas(int64(0), 10)
	if err != nil {
		t.Fatalf("GetInputDatas failed: %v", err)
	}

	if len(datas) == 0 {
		t.Fatal("No data read")
	}

	if len(datas) > 10 {
		t.Errorf("Read data exceeds limit: expected <= 10, got %d", len(datas))
	}

	// Verify temp table created
	if operator.tempTable == "" {
		t.Error("temp table not created")
	}

	// Verify temp table exists
	tempTableName := operator.tempTable
	if strings.Contains(tempTableName, ".") {
		parts := strings.Split(tempTableName, ".")
		tempTableName = parts[len(parts)-1]
	}

	var tableExists int
	err = db.QueryRow("SELECT COUNT(*) FROM information_schema.tables WHERE table_schema='test_db' AND table_name=?", tempTableName).Scan(&tableExists)
	if err != nil {
		t.Errorf("query temp table failed: %v", err)
	}
	if tableExists == 0 {
		t.Errorf("temp table does not exist: %s (full name: %s)", tempTableName, operator.tempTable)
	} else {
		t.Logf("temp table created: %s", tempTableName)
	}

	// Second read - should use existing temp table
	lastId := datas[len(datas)-1].Id
	datas2, err := operator.GetInputDatas(lastId, 10)
	if err != nil {
		t.Fatalf("Second GetInputDatas failed: %v", err)
	}

	t.Logf("temp table name: %s", operator.tempTable)
	t.Logf("First read %d records, second read %d records", len(datas), len(datas2))
}

// TestMysqlSourceOperator_GetInputDatas_Pagination - Test paginated read
func TestMysqlSourceOperator_GetInputDatas_Pagination(t *testing.T) {
	db := setupMysqlSourceTestDB(t)
	if db == nil {
		return
	}
	defer cleanupMysqlSourceTestDB(t, db)

	operator := NewMysqlSourceOperator(testMysqlSource, testMysqlSourceTransformWithIncremental)
	defer operator.Close()

	// Paginate read all data
	var allDatas []*datamodel.InputData
	lastId := int64(0)
	pageSize := int64(15)

	for {
		datas, err := operator.GetInputDatas(lastId, pageSize)
		if err != nil {
			t.Fatalf("paginated read failed: %v", err)
		}

		if len(datas) == 0 {
			break
		}

		allDatas = append(allDatas, datas...)
		lastId = datas[len(datas)-1].Id

		t.Logf("read page %d , got %d records, lastId = %d", len(allDatas)/int(pageSize)+1, len(datas), lastId)

		if len(datas) < int(pageSize) {
			break
		}
	}

	// Verify total data read (should be data satisfying score > 60)
	// Test data: score from 51 to 150, 90 records satisfy > 60
	expectedCount := 90
	if len(allDatas) != expectedCount {
		t.Errorf("paginated read total data count incorrect: expected %d, actual %d", expectedCount, len(allDatas))
	}

	// Verify data ID increasing
	for i := 1; i < len(allDatas); i++ {
		if allDatas[i].Id <= allDatas[i-1].Id {
			t.Errorf("data ID not incremented: index %d (id=%d) <= index %d (id=%d)",
				i, allDatas[i].Id, i-1, allDatas[i-1].Id)
			break
		}
	}

	t.Logf("paginated read complete, 共 %d records", len(allDatas))
}

// TestMysqlSourceOperator_Close - test Close connection
func TestMysqlSourceOperator_Close(t *testing.T) {
	db := setupMysqlSourceTestDB(t)
	if db == nil {
		return
	}
	defer cleanupMysqlSourceTestDB(t, db)

	operator := NewMysqlSourceOperator(testMysqlSource, testMysqlSourceTransformWithIncremental)

	// Establish connection first
	_, err := operator.getDB()
	if err != nil {
		t.Fatalf("getDB failed: %v", err)
	}

	// Close connection
	err = operator.Close()
	if err != nil {
		t.Errorf("Close failed: %v", err)
	}

	// Verify connection closed
	if operator.db != nil {
		err = operator.db.Ping()
		if err == nil {
			t.Error("connection not closed properly")
		}
	}
}

// BenchmarkMysqlSourceOperator_GetInputDatas - Performance test
func BenchmarkMysqlSourceOperator_GetInputDatas(b *testing.B) {
	t := &testing.T{}
	db := setupMysqlSourceTestDB(t)
	if db == nil {
		b.Skip("cannot connect to database")
		return
	}
	defer cleanupMysqlSourceTestDB(t, db)

	operator := NewMysqlSourceOperator(testMysqlSource, testMysqlSourceTransformWithIncremental)
	defer operator.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := operator.GetInputDatas(int64(0), 10)
		if err != nil {
			b.Fatalf("GetInputDatas failed: %v", err)
		}
	}
}