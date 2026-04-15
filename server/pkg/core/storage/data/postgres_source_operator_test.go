package data

import (
	"database/sql"
	"fmt"
	"strings"
	"testing"

	_ "github.com/lib/pq"
	"github.com/sohu-mptc/dpilot/server/pkg/core/models"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/data/datamodel"
)

// Test configuration - from conf/job.yaml
var (
	testPostgresSource = &models.DataSource{
		Type:     "postgres",
		Ip:       "127.0.0.1",
		Port:     5432,
		Username: "postgres",
		Password: "root123",
	}

	testPostgresSourceTransformWithIncremental = &models.Transform{
		SourceTable:      "test_source",
		SinkTable:        "test_sink",
		Projection:       "id, name, score",
		Filter:           "score > 60",
		IncrementalField: "id",
		IncrementalOrder: "ASC",
		Description:      "test with incremental field",
	}

	testPostgresSourceTransformWithoutIncremental = &models.Transform{
		SourceTable:      "test_source",
		SinkTable:        "test_sink",
		Projection:       "id, name, score",
		Filter:           "score > 60",
		RownumOrderField: "id",
		Description:      "test without incremental field",
	}
)

// setupPostgresSourceTestDB - Create test databaseandtables
func setupPostgresSourceTestDB(t *testing.T) *sql.DB {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=postgres sslmode=disable",
		testPostgresSource.Ip, testPostgresSource.Port, testPostgresSource.Username, testPostgresSource.Password)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Skipf("cannot connect to PostgreSQL: %v (skipping test)", err)
		return nil
	}

	if err := db.Ping(); err != nil {
		t.Skipf("无法 ping PostgreSQL: %v (skipping test)", err)
		db.Close()
		return nil
	}

	// Create source table
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS test_source (
			id SERIAL PRIMARY KEY,
			name VARCHAR(100),
			score INTEGER,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		t.Fatalf("Create source tablefailed: %v", err)
	}

	// Empty table data
	_, _ = db.Exec("TRUNCATE TABLE test_source RESTART IDENTITY CASCADE")

	// Insert test data
	for i := 1; i <= 100; i++ {
		_, err = db.Exec("INSERT INTO test_source (name, score) VALUES ($1, $2)",
			fmt.Sprintf("user_%d", i), 50+i)
		if err != nil {
			t.Fatalf("Insert test datafailed: %v", err)
		}
	}

	return db
}

// cleanupPostgresSourceTestDB - clean up test database
func cleanupPostgresSourceTestDB(t *testing.T, db *sql.DB) {
	if db == nil {
		return
	}

	// Delete temp table
	rows, _ := db.Query("SELECT tablename FROM pg_tables WHERE schemaname='public' AND tablename LIKE '%_temp_%'")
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
	_, _ = db.Exec("TRUNCATE TABLE test_source RESTART IDENTITY CASCADE")

	db.Close()
}

// TestNewPostgresSourceOperator - testcreate PostgresSourceOperator
func TestNewPostgresSourceOperator(t *testing.T) {
	operator := NewPostgresSourceOperator(testPostgresSource, testPostgresSourceTransformWithIncremental)

	if operator == nil {
		t.Fatal("NewPostgresSourceOperator returned nil")
	}

	if operator.source != testPostgresSource {
		t.Error("source not set correctly")
	}

	if operator.transform != testPostgresSourceTransformWithIncremental {
		t.Error("transform not set correctly")
	}
}

// TestPostgresSourceOperator_GetDB - testdatabase connection
func TestPostgresSourceOperator_GetDB(t *testing.T) {
	db := setupPostgresSourceTestDB(t)
	if db == nil {
		return
	}
	defer cleanupPostgresSourceTestDB(t, db)

	operator := NewPostgresSourceOperator(testPostgresSource, testPostgresSourceTransformWithIncremental)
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
		t.Errorf("database connectionnot available: %v", err)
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

// TestPostgresSourceOperator_GetInputDatas_WithIncrementalField - testreading data with incremental field
func TestPostgresSourceOperator_GetInputDatas_WithIncrementalField(t *testing.T) {
	db := setupPostgresSourceTestDB(t)
	if db == nil {
		return
	}
	defer cleanupPostgresSourceTestDB(t, db)

	operator := NewPostgresSourceOperator(testPostgresSource, testPostgresSourceTransformWithIncremental)
	defer operator.Close()

	// First read
	datas, err := operator.GetInputDatas(int64(0), 10)
	if err != nil {
		t.Fatalf("GetInputDatas failed: %v", err)
	}

	if len(datas) == 0 {
		t.Fatal("no data read")
	}

	if len(datas) > 10 {
		t.Errorf("read data exceeds limit: expected <= 10, actual %d", len(datas))
	}

	// Verify data content
	firstData := datas[0]
	if firstData.Id == 0 {
		t.Error("data ID is 0")
	}

	if firstData.Data == nil {
		t.Fatal("data Data is nil")
	}

	// Verify field exists
	if _, ok := firstData.Data["name"]; !ok {
		t.Error("data missing name 字段")
	}

	if _, ok := firstData.Data["score"]; !ok {
		t.Error("data missing score 字段")
	}

	// Verify filter condition (score > 60)
	score, ok := firstData.Data["score"]
	if ok {
		var scoreVal int64
		switch v := score.(type) {
		case int64:
			scoreVal = v
		case int32:
			scoreVal = int64(v)
		case int:
			scoreVal = int64(v)
		}
		if scoreVal <= 60 {
			t.Errorf("filter condition not applied: score = %d, expected > 60", scoreVal)
		}
	}

	// Second read - use last ID from previous
	lastId := datas[len(datas)-1].Id
	datas2, err := operator.GetInputDatas(lastId, 10)
	if err != nil {
		t.Fatalf("second GetInputDatas failed: %v", err)
	}

	// Verify incremental read
	if len(datas2) > 0 && datas2[0].Id <= lastId {
		t.Errorf("incremental readfailed: new data ID (%d) <= last previous ID (%d)", datas2[0].Id, lastId)
	}

	t.Logf("First read %d records, second读取 %d records", len(datas), len(datas2))
}

// TestPostgresSourceOperator_GetInputDatas_WithoutIncrementalField - test reading data using temp tables
func TestPostgresSourceOperator_GetInputDatas_WithoutIncrementalField(t *testing.T) {
	db := setupPostgresSourceTestDB(t)
	if db == nil {
		return
	}
	defer cleanupPostgresSourceTestDB(t, db)

	operator := NewPostgresSourceOperator(testPostgresSource, testPostgresSourceTransformWithoutIncremental)
	defer operator.Close()

	// First read - will create temp table
	datas, err := operator.GetInputDatas(int64(0), 10)
	if err != nil {
		t.Fatalf("GetInputDatas failed: %v", err)
	}

	if len(datas) == 0 {
		t.Fatal("no data read")
	}

	if len(datas) > 10 {
		t.Errorf("read data exceeds limit: expected <= 10, actual %d", len(datas))
	}

	// Verify temp table created
	if operator.tempTable == "" {
		t.Error("temp tablenot created")
	}

	// Verify temp table exists
	tempTableName := operator.tempTable
	if strings.Contains(tempTableName, ".") {
		parts := strings.Split(tempTableName, ".")
		tempTableName = parts[len(parts)-1]
	}

	var tableExists int
	err = db.QueryRow("SELECT COUNT(*) FROM pg_tables WHERE schemaname='public' AND tablename=$1", tempTableName).Scan(&tableExists)
	if err != nil {
		t.Errorf("查询temp tablefailed: %v", err)
	}
	if tableExists == 0 {
		t.Errorf("temp table不存在: %s (full name: %s)", tempTableName, operator.tempTable)
	} else {
		t.Logf("temp tablecreated: %s", tempTableName)
	}

	// Second read - should use existing temp table
	lastId := datas[len(datas)-1].Id
	datas2, err := operator.GetInputDatas(lastId, 10)
	if err != nil {
		t.Fatalf("second GetInputDatas failed: %v", err)
	}

	t.Logf("temp tablename: %s", operator.tempTable)
	t.Logf("First read %d records, second读取 %d records", len(datas), len(datas2))
}

// TestPostgresSourceOperator_GetInputDatas_Pagination - testpaginated read
func TestPostgresSourceOperator_GetInputDatas_Pagination(t *testing.T) {
	db := setupPostgresSourceTestDB(t)
	if db == nil {
		return
	}
	defer cleanupPostgresSourceTestDB(t, db)

	operator := NewPostgresSourceOperator(testPostgresSource, testPostgresSourceTransformWithIncremental)
	defer operator.Close()

	// Paginate read all data
	var allDatas []*datamodel.InputData
	lastId := int64(0)
	pageSize := int64(15)

	for {
		datas, err := operator.GetInputDatas(lastId, pageSize)
		if err != nil {
			t.Fatalf("paginated readfailed: %v", err)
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
		t.Errorf("paginated readtotal data count incorrect: expected %d, actual %d", expectedCount, len(allDatas))
	}

	// Verify data ID increasing
	for i := 1; i < len(allDatas); i++ {
		if allDatas[i].Id <= allDatas[i-1].Id {
			t.Errorf("data ID not incremented: index %d (id=%d) <= index %d (id=%d)",
				i, allDatas[i].Id, i-1, allDatas[i-1].Id)
			break
		}
	}

	t.Logf("paginated readcomplete, 共 %d records", len(allDatas))
}

// TestPostgresSourceOperator_Close - testClose connection
func TestPostgresSourceOperator_Close(t *testing.T) {
	db := setupPostgresSourceTestDB(t)
	if db == nil {
		return
	}
	defer cleanupPostgresSourceTestDB(t, db)

	operator := NewPostgresSourceOperator(testPostgresSource, testPostgresSourceTransformWithIncremental)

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
			t.Error("连接未正确关闭")
		}
	}
}

// BenchmarkPostgresSourceOperator_GetInputDatas - Performance test
func BenchmarkPostgresSourceOperator_GetInputDatas(b *testing.B) {
	t := &testing.T{}
	db := setupPostgresSourceTestDB(t)
	if db == nil {
		b.Skip("cannot connect todatabase")
		return
	}
	defer cleanupPostgresSourceTestDB(t, db)

	operator := NewPostgresSourceOperator(testPostgresSource, testPostgresSourceTransformWithIncremental)
	defer operator.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := operator.GetInputDatas(int64(0), 10)
		if err != nil {
			b.Fatalf("GetInputDatas failed: %v", err)
		}
	}
}