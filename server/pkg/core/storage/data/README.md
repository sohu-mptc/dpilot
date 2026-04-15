# Database Operators

本目录包含针对不同数据库的操作实现，已拆分为 Source 和 Sink 两种操作器。

## 文件说明

### 接口定义
- **文件**: `data_operator.go`
- **接口**:
  - `SourceDataOperator` - 数据源读取接口
  - `SinkDataOperator` - 数据目标写入接口

### MySQL Operators
- **Source Operator**: `mysql_source_operator.go` - 从 MySQL 读取数据
- **Sink Operator**: `mysql_sink_operator.go` - 向 MySQL 写入数据
- **Source 测试**: `mysql_source_operator_test.go`
- **Sink 测试**: `mysql_sink_operator_test.go`
- **驱动**: `github.com/go-sql-driver/mysql`

### PostgreSQL Operators
- **Source Operator**: `postgres_source_operator.go` - 从 PostgreSQL 读取数据
- **Sink Operator**: `postgres_sink_operator.go` - 向 PostgreSQL 写入数据
- **Source 测试**: `postgres_source_operator_test.go`
- **Sink 测试**: `postgres_sink_operator_test.go`
- **驱动**: `github.com/lib/pq`

### 已废弃文件
- `mysql_operator.go` - 已拆分为 `mysql_source_operator.go` 和 `mysql_sink_operator.go`
- `postgres_operator.go` - 已拆分为 `postgres_source_operator.go` 和 `postgres_sink_operator.go`
- `mysql_operator_test.go` - 已拆分为对应的测试文件
- `postgres_operator_test.go` - 已拆分为对应的测试文件

## 架构设计

### 接口分离原则

将数据操作拆分为两个独立接口：

```go
// SourceDataOperator - 数据源读取接口
type SourceDataOperator interface {
    GetInputDatas(lastId any, limit int64) ([]*datamodel.InputData, error)
}

// SinkDataOperator - 数据目标写入接口
type SinkDataOperator interface {
    AddOutputData(data map[string]any) error
}
```

**优势：**
1. **职责单一** - 每个操作器只负责一个方向的数据流
2. **灵活组合** - 可以独立使用 Source 或 Sink
3. **易于扩展** - 新增数据库类型只需实现对应接口
4. **测试隔离** - Source 和 Sink 的测试完全独立

## 主要区别

### 1. 连接字符串格式

**MySQL:**
```go
dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/?charset=utf8mb4&parseTime=True&loc=Local",
    username, password, ip, port)
```

**PostgreSQL:**
```go
dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s sslmode=disable",
    ip, port, username, password)
```

### 2. SQL 占位符

**MySQL:** 使用 `?` 作为占位符
```sql
SELECT * FROM table WHERE id > ? LIMIT ?
INSERT INTO table (col1, col2) VALUES (?, ?)
```

**PostgreSQL:** 使用 `$1, $2, $3...` 作为占位符
```sql
SELECT * FROM table WHERE id > $1 LIMIT $2
INSERT INTO table (col1, col2) VALUES ($1, $2)
```

### 3. 自增字段

**MySQL:**
```sql
id INT AUTO_INCREMENT PRIMARY KEY
```

**PostgreSQL:**
```sql
id SERIAL PRIMARY KEY
```

### 4. 清空表

**MySQL:**
```sql
TRUNCATE TABLE table_name
```

**PostgreSQL:**
```sql
TRUNCATE TABLE table_name RESTART IDENTITY CASCADE
```

### 5. 查询系统表

**MySQL:**
```sql
SELECT COUNT(*) FROM information_schema.tables 
WHERE table_schema='db_name' AND table_name='table_name'
```

**PostgreSQL:**
```sql
SELECT COUNT(*) FROM pg_tables 
WHERE schemaname='public' AND tablename='table_name'
```

## 共同特性

### Source Operator 特性

1. **增量字段读取** - 使用指定的增量字段进行分页读取
2. **临时表读取** - 当没有增量字段时，创建带 `__row_num` 的临时表
3. **过滤条件** - 支持自定义 WHERE 条件
4. **连接缓存** - 复用数据库连接
5. **线程安全** - 使用 `sync.Once` 确保临时表只创建一次

### Sink Operator 特性

1. **动态 INSERT** - 根据数据 map 动态构建 INSERT 语句
2. **连接缓存** - 复用数据库连接
3. **错误处理** - 完善的错误日志记录

## 运行测试

### MySQL 测试

**Source Operator:**
```bash
cd server/pkg/dpilot/storage/data
go test -v -run TestMysqlSourceOperator
```

**Sink Operator:**
```bash
go test -v -run TestMysqlSinkOperator
```

### PostgreSQL 测试

**Source Operator:**
```bash
go test -v -run TestPostgresSourceOperator
```

**Sink Operator:**
```bash
go test -v -run TestPostgresSinkOperator
```

### 运行所有测试
```bash
go test -v
```

### 性能测试
```bash
# MySQL Source
go test -bench=BenchmarkMysqlSourceOperator -benchmem

# MySQL Sink
go test -bench=BenchmarkMysqlSinkOperator -benchmem

# PostgreSQL Source
go test -bench=BenchmarkPostgresSourceOperator -benchmem

# PostgreSQL Sink
go test -bench=BenchmarkPostgresSinkOperator -benchmem
```

## 配置要求

测试需要本地运行相应的数据库服务：

**MySQL:**
- 地址: 127.0.0.1:3306
- 用户: root
- 密码: root123

**PostgreSQL:**
- 地址: 127.0.0.1:5432
- 用户: postgres
- 密码: root123

如果数据库不可用，测试会自动跳过。

## 使用示例

### 读取数据（Source）

```go
// MySQL
source := &models.DataSource{
    Type:     "mysql",
    Ip:       "127.0.0.1",
    Port:     3306,
    Username: "root",
    Password: "root123",
}

transform := &models.Transform{
    SourceTable:      "db.table",
    IncrementalField: "id",
    IncrementalOrder: "ASC",
    Filter:           "status = 'active'",
}

sourceOp := NewMysqlSourceOperator(source, transform)
defer sourceOp.Close()

datas, err := sourceOp.GetInputDatas(0, 100)
```

### 写入数据（Sink）

```go
// PostgreSQL
sink := &models.DataSource{
    Type:     "postgres",
    Ip:       "127.0.0.1",
    Port:     5432,
    Username: "postgres",
    Password: "root123",
}

transform := &models.Transform{
    SinkTable: "public.target_table",
}

sinkOp := NewPostgresSinkOperator(sink, transform)
defer sinkOp.Close()

data := map[string]any{
    "id":    1,
    "name":  "test",
    "score": 95,
}

err := sinkOp.AddOutputData(data)
```

## 测试覆盖

### Source Operator 测试（每个数据库）
1. 创建操作器
2. 数据库连接和缓存
3. 使用增量字段读取数据
4. 使用临时表读取数据
5. 分页读取
6. 关闭连接
7. 性能基准测试

### Sink Operator 测试（每个数据库）
1. 创建操作器
2. 数据库连接和缓存
3. 写入单条数据
4. 写入空数据（错误处理）
5. 批量写入数据
6. 关闭连接
7. 性能基准测试
