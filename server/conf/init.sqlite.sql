-- DPilot 数据库初始化脚本
-- SQLite 数据库

-- 用户表
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT UNIQUE NOT NULL,
    password TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT 'user',
    email TEXT,
    must_change_password INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);

-- 插入默认管理员账户 (用户名: admin, 密码: admin123)
-- 密码使用 bcrypt 加密
INSERT OR IGNORE INTO users (username, password, role, email, must_change_password)
VALUES ('admin', '$2a$10$VEQ.LqiBvywcWxPZdFL8musXWmORrN.OVAKvNhbsma6INbeU5Oqxa', 'sys_admin', 'admin@dpilot.com', 1);

-- 团队表
CREATE TABLE IF NOT EXISTS teams (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT UNIQUE NOT NULL,  -- 逻辑ID，唯一标识
    title TEXT NOT NULL,         -- 显示名称，前端页面展示
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 创建默认管理组
INSERT OR IGNORE INTO teams (name, title) VALUES ('admin_team', 'Admin Team');

-- 创建用户-团队多对多关系表
CREATE TABLE IF NOT EXISTS user_teams (
    user_id INTEGER NOT NULL,
    team_name TEXT NOT NULL,
    team_role TEXT NOT NULL DEFAULT 'team_member',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, team_name),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (team_name) REFERENCES teams(name) ON DELETE CASCADE
);

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_user_teams_user_id ON user_teams(user_id);
CREATE INDEX IF NOT EXISTS idx_user_teams_team_name ON user_teams(team_name);

-- 默认管理员加入默认管理组并拥有团队管理员权限
INSERT OR IGNORE INTO user_teams (user_id, team_name, team_role)
SELECT id, 'admin_team', 'team_admin' FROM users WHERE role = 'sys_admin';

-- Dify 平台配置表
CREATE TABLE IF NOT EXISTS dify_config (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    platform_url TEXT NOT NULL,
    db_datasource TEXT NOT NULL,
    db_host TEXT NOT NULL,
    db_port INTEGER NOT NULL,
    db_user TEXT NOT NULL,
    db_password TEXT NOT NULL,
    enabled INTEGER DEFAULT 1,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- N8N 平台配置表
CREATE TABLE IF NOT EXISTS n8n_config (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    platform_url TEXT NOT NULL,
    enabled INTEGER DEFAULT 1,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 服务配置表 (预留其他配置)
CREATE TABLE IF NOT EXISTS service_configs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    service_type TEXT NOT NULL,
    config_name TEXT NOT NULL,
    config_data TEXT,
    enabled INTEGER DEFAULT 1,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 作业管理表
CREATE TABLE IF NOT EXISTS job (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    created_by TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    status INTEGER DEFAULT 0, -- 状态 (整型: 0为停止, 1为运行)
    team_name TEXT -- 所属团队，关联teams.name
);

-- 创建索引以提高查询性能
CREATE INDEX IF NOT EXISTS idx_job_status ON job(status);
CREATE INDEX IF NOT EXISTS idx_job_created_by ON job(created_by);
CREATE INDEX IF NOT EXISTS idx_job_created_at ON job(created_at);
CREATE INDEX IF NOT EXISTS idx_job_title ON job(title);
CREATE INDEX IF NOT EXISTS idx_job_team_name ON job(team_name);
CREATE INDEX IF NOT EXISTS idx_job_team_status ON job(team_name, status);

-- 作业执行记录表
CREATE TABLE IF NOT EXISTS execute_record (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    job_id TEXT UNIQUE NOT NULL,
    last_id INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_execute_record_job_id ON execute_record(job_id);

-- dify_func 表 (兼容旧版本)
CREATE TABLE IF NOT EXISTS dify_func (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    app_id TEXT NOT NULL,
    created_time DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_dify_func_name ON dify_func(name);
CREATE INDEX IF NOT EXISTS idx_dify_func_app_id ON dify_func(app_id);

-- 作业管理表 (预留，兼容旧版本)
CREATE TABLE IF NOT EXISTS jobs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    job_name TEXT NOT NULL,
    job_type TEXT,
    status TEXT DEFAULT 'pending',
    config TEXT,
    created_by INTEGER,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL
);

-- 作业执行历史表 (预留)
CREATE TABLE IF NOT EXISTS job_executions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    job_id INTEGER NOT NULL,
    status TEXT,
    start_time DATETIME,
    end_time DATETIME,
    result TEXT,
    error_message TEXT,
    FOREIGN KEY (job_id) REFERENCES jobs(id) ON DELETE CASCADE
);

-- 作业执行进度表
CREATE TABLE IF NOT EXISTS job_execution_progress (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    job_id INTEGER NOT NULL,
    projection_id INTEGER NOT NULL,

    -- 数据统计
    total_rows INTEGER DEFAULT 0,
    pending_rows INTEGER DEFAULT 0,
    loading_rows INTEGER DEFAULT 0,
    processing_rows INTEGER DEFAULT 0,
    completed_rows INTEGER DEFAULT 0,
    success_rows INTEGER DEFAULT 0,
    failed_rows INTEGER DEFAULT 0,

    -- 时间戳
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,

    UNIQUE(job_id, projection_id),
    FOREIGN KEY(job_id) REFERENCES job(id) ON DELETE CASCADE
);

-- 创建索引以加快查询
CREATE INDEX IF NOT EXISTS idx_job_execution_progress_job_id ON job_execution_progress(job_id);
CREATE INDEX IF NOT EXISTS idx_job_execution_progress_updated_at ON job_execution_progress(updated_at);
