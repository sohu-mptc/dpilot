# 安全修复迁移指南

本文档提供从旧代码迁移到安全修复版本的详细指南。

## 数据库操作迁移

### PostgreSQL 迁移

#### 旧代码模式
```go
// 旧方式 - 不安全
func QueryUser(userId string) error {
    sqlStr := fmt.Sprintf("SELECT * FROM users WHERE id='%s'", userId)
    rows, err := db.QueryRows(connStr, sqlStr)
    // ...
}
```

#### 新代码模式
```go
// 新方式 - 安全
func QueryUser(userId string) error {
    sqlStr := "SELECT * FROM users WHERE id=$1"
    rows, err := db.QueryRows(connStr, sqlStr, userId)
    // ...
}
```

### MySQL 迁移

#### 旧代码模式
```go
// 旧方式 - 不安全
sqlStr := fmt.Sprintf("SELECT * FROM users WHERE id=%d", userId)
rows, err := m.mysqlDB.QueryRows(sqlStr)
```

#### 新代码模式
```go
// 新方式 - 安全
sqlStr := "SELECT * FROM users WHERE id=?"
rows, err := m.mysqlDB.QueryRows(sqlStr, userId)
```

### 连接池使用

#### 初始化连接池
```go
// 在应用启动时初始化
import "github.com/sohu-mptc/dpilot/server/pkg/scheduler/storage/postgre"

func InitDatabase(config *configuration.EnvConfig) error {
    pool, err := postgre.GetConnectionPool(config)
    if err != nil {
        return fmt.Errorf("failed to initialize connection pool: %w", err)
    }
    
    // 测试连接
    db := pool.GetDifyDB()
    if err := db.Ping(); err != nil {
        return fmt.Errorf("failed to ping database: %w", err)
    }
    
    return nil
}
```

#### 使用连接池
```go
// 获取连接池实例
pool, err := postgre.GetConnectionPool(config)
if err != nil {
    return err
}

// 使用Dify数据库
db := pool.GetDifyDB()
rows, err := db.Query("SELECT * FROM users WHERE id=$1", userId)
if err != nil {
    return err
}
defer rows.Close()

// 处理结果
for rows.Next() {
    // ...
}
```

## 命令执行迁移

### 旧代码模式
```go
// 不安全 - 字符串拼接
cmd := "python " + scriptPath
result, err := shellutils.RunStringWithTimeout(cmd, 5000)
```

### 新代码模式
```go
// 安全 - 使用exec.Command
import "os/exec"

cmd := exec.Command("python", scriptPath)
cmd.Stdout = buf
cmd.Stderr = buf
err := cmd.Run()
```

### CodeNode 迁移

旧的 `code_node.go` 已自动更新，无需手动修改。新版本包含：
- 路径验证
- RunId清理
- 安全的命令执行

## HTTP请求迁移

### 添加URL验证

#### 旧代码
```go
resp, err := http.Get(fileURL)
```

#### 新代码
```go
import "github.com/sohu-mptc/dpilot/server/pkg/utils/httputils"

// 验证URL
if err := httputils.ValidateURL(fileURL); err != nil {
    return fmt.Errorf("invalid URL: %w", err)
}

// 创建带超时的客户端
client := &http.Client{
    Timeout: httputils.DefaultTimeout,
}

resp, err := client.Get(fileURL)
```

### 限制下载大小

```go
// 限制读取大小
limitedReader := io.LimitReader(resp.Body, httputils.MaxDownloadSize)
data, err := io.ReadAll(limitedReader)

// 检查是否达到限制
if len(data) >= httputils.MaxDownloadSize {
    return fmt.Errorf("file too large")
}
```

## 文件操作迁移

### 路径验证

#### 旧代码
```go
workDir := path.Join(baseDir, runId)
```

#### 新代码
```go
import "github.com/sohu-mptc/dpilot/server/pkg/utils/fileutils"

// 清理用户输入
sanitizedRunId := sanitizePathComponent(runId)
workDir := path.Join(baseDir, sanitizedRunId)

// 验证路径
if !fileutils.IsPathWithinBase(baseDir, workDir) {
    return errors.New("invalid path")
}
```

### 安全的路径拼接

```go
// 使用SafeJoin
safePath, err := fileutils.SafeJoin(baseDir, "subdir", filename)
if err != nil {
    return fmt.Errorf("invalid path: %w", err)
}
```

## 编译和测试

### 1. 更新依赖

```bash
go mod tidy
```

### 2. 编译项目

```bash
make build
# 或
go build -o bin/dpilot cmd/dpilot/dpilot.go
```

### 3. 运行测试

```bash
go test ./...
```

### 4. 检查潜在问题

```bash
# 使用go vet检查
go vet ./...

# 使用golangci-lint（如果安装）
golangci-lint run
```

## 常见问题

### Q1: 编译错误 - 参数不匹配

**错误信息：**
```
not enough arguments in call to m.postgreDB.QueryRows
```

**解决方案：**
更新调用代码，添加参数：
```go
// 旧
rows, err := m.postgreDB.QueryRows(connStr, sqlStr)

// 新
rows, err := m.postgreDB.QueryRows(connStr, sqlStr, arg1, arg2)
```

### Q2: 连接池初始化失败

**错误信息：**
```
failed to initialize connection pool
```

**解决方案：**
1. 检查数据库配置是否正确
2. 确保数据库服务正在运行
3. 检查网络连接

### Q3: URL验证失败

**错误信息：**
```
URL validation failed: access to private IP addresses is not allowed
```

**解决方案：**
这是预期行为，用于防止SSRF攻击。如果需要访问内网地址（仅用于开发环境），可以：
1. 使用公网地址
2. 在开发环境中临时禁用验证（不推荐）

### Q4: 路径验证失败

**错误信息：**
```
path traversal detected
```

**解决方案：**
检查路径中是否包含 `..` 或其他危险字符。使用 `sanitizePathComponent` 清理输入。

## 性能影响

### 连接池
- ✅ **改善**：减少连接创建/销毁开销
- ✅ **改善**：更好的资源利用
- ⚠️ **注意**：需要合理配置连接池大小

### URL验证
- ⚠️ **轻微影响**：每次HTTP请求增加DNS查询
- 💡 **建议**：可以添加DNS缓存优化

### 路径验证
- ✅ **影响极小**：字符串操作开销可忽略

## 回滚方案

如果遇到严重问题需要回滚：

```bash
# 1. 回退到之前的提交
git log --oneline  # 查找修复前的commit
git revert <commit-hash>

# 2. 或使用git reset（谨慎使用）
git reset --hard <commit-hash>

# 3. 重新编译
make build
```

## 监控建议

### 1. 数据库连接监控

```go
// 定期检查连接池状态
stats := db.Stats()
log.Printf("OpenConnections: %d, InUse: %d, Idle: %d", 
    stats.OpenConnections, stats.InUse, stats.Idle)
```

### 2. 错误日志监控

关注以下错误模式：
- SQL注入尝试（参数化查询会安全处理）
- URL验证失败（可能的SSRF攻击）
- 路径遍历尝试

### 3. 性能监控

```go
// 记录查询时间
start := time.Now()
rows, err := db.Query(sqlStr, args...)
duration := time.Since(start)
if duration > 100*time.Millisecond {
    log.Printf("Slow query: %v, duration: %v", sqlStr, duration)
}
```

## 后续优化建议

1. **添加缓存层**
   - Redis缓存频繁查询的数据
   - 减少数据库压力

2. **实施读写分离**
   - 主库处理写操作
   - 从库处理读操作

3. **添加监控告警**
   - Prometheus + Grafana
   - 实时监控系统状态

4. **定期安全审计**
   - 使用自动化工具扫描
   - 定期人工代码审查

---
如有问题，请联系开发团队。
