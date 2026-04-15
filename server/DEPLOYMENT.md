# DPilot 部署指南

## 快速开始

修改后的 dpilot 支持从任意目录运行，无需在 `./bin/` 目录中执行。

### 部署步骤

1. **编译二进制文件**
   ```bash
   cd server
   make build
   ```
   生成的二进制文件位于 `bin/dpilot`

2. **准备配置文件**
   ```bash
   # 复制日志配置文件
   cp conf/log_conf.json.example conf/log_conf.json

   # 根据需要编辑配置
   vim conf/log_conf.json
   ```

3. **部署到目标目录**
   ```bash
   # 创建部署目录
   mkdir -p /opt/dpilot

   # 复制二进制文件和配置目录
   cp bin/dpilot /opt/dpilot/
   cp -r conf /opt/dpilot/
   ```

4. **从任意目录运行**
   ```bash
   # 从任何目录都可以运行
   /opt/dpilot/dpilot

   # 或者
   cd /tmp
   /opt/dpilot/dpilot
   ```

## 配置文件查找优先级

dpilot 按以下优先级查找配置文件：

1. **环境变量** `LOG_CONFIG_PATH`
   ```bash
   export LOG_CONFIG_PATH=/custom/path/log_conf.json
   ./dpilot
   ```

2. **命令行参数** `--log_config=path`
   ```bash
   ./dpilot --log_config=/custom/path/log_conf.json
   ```

3. **当前工作目录** `./log_conf.json`
   ```bash
   cd /path/with/log_conf.json
   ./dpilot
   ```

4. **相对于可执行文件** `<binary_dir>/conf/log_conf.json` ✅ **推荐**
   ```bash
   # 将 conf 目录放在二进制文件同级目录
   /opt/dpilot/
   ├── dpilot
   └── conf/
       ├── log_conf.json
       └── init.sql
   ```

5. **默认路径**（如果以上都不存在则报错）

## 文件结构

部署后的目录结构应该如下：

```
/opt/dpilot/
├── dpilot                    # 可执行二进制文件
└── conf/
    ├── log_conf.json         # 日志配置（从 log_conf.json.example 复制）
    ├── init.sql              # 数据库初始化脚本
    ├── job.yaml              # 示例 job 配置
    └── ...                   # 其他配置文件
```

## 环境变量配置

dpilot 支持通过环境变量配置数据库连接：

```bash
export DPILOT_DB_HOST=localhost
export DPILOT_DB_PORT=5432
export DPILOT_DB_USER=postgres
export DPILOT_DB_PASSWORD=your_password
export JWT_SECRET=your_jwt_secret

./dpilot
```

## 日志配置

编辑 `conf/log_conf.json` 来配置日志输出：

```json
{
  "log_file": "log/dpilot.log",
  "log_file_max_size": 104857600,
  "verbose": 2,
  "also_log_to_stderr": true,
  "log_to_stderr": false
}
```

## 故障排查

### 问题：找不到 log_conf.json

**解决方案**：
1. 确保 `conf/log_conf.json` 存在于二进制文件同级目录
2. 或设置 `LOG_CONFIG_PATH` 环境变量
3. 或使用 `--log_config` 命令行参数

### 问题：找不到 init.sql

**解决方案**：
1. 确保 `conf/init.sql` 存在于二进制文件同级目录
2. 或从二进制文件所在目录运行

### 问题：数据库连接失败

**解决方案**：
1. 检查环境变量配置
2. 确保 PostgreSQL 服务正在运行
3. 验证数据库凭证

## 修改说明

本版本对以下文件进行了修改，以支持从任意目录运行：

### 1. `cmd/dpilot/app/configuration/log_config.go`
- 添加了 `path/filepath` 导入
- 修改 `parseLogConfFilePath()` 函数，增加相对于可执行文件的路径查找

### 2. `cmd/dpilot/app/server.go`
- 添加了 `path/filepath` 导入
- 新增 `findInitSQLPath()` 函数，用于查找 `init.sql` 文件
- 修改 `ensureDPilotDBInitialized()` 函数，使用新的路径查找函数

这些修改确保了 dpilot 能够自动定位配置文件，无论从哪个工作目录运行都能正常工作。
