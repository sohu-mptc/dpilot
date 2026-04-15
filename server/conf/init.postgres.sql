-- DPilot 数据库初始化脚本
-- PostgreSQL 数据库

-- 用户表
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    role VARCHAR(20) NOT NULL DEFAULT 'user', -- 'sys_admin' 或 'user'
    email VARCHAR(100),
    must_change_password BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);

-- 插入默认管理员账户 (用户名: admin, 密码: admin123)
-- 密码使用 bcrypt 加密
INSERT INTO users (username, password, role, email, must_change_password)
VALUES ('admin', '$2a$10$VEQ.LqiBvywcWxPZdFL8musXWmORrN.OVAKvNhbsma6INbeU5Oqxa', 'sys_admin', 'admin@dpilot.com', TRUE)
ON CONFLICT (username) DO NOTHING;

-- 团队表
CREATE TABLE IF NOT EXISTS teams (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) UNIQUE NOT NULL,  -- 逻辑ID，唯一标识
    title VARCHAR(100) NOT NULL,         -- 显示名称，前端页面展示
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 创建默认管理组
INSERT INTO teams (name, title) VALUES ('admin_team', 'Admin Team') ON CONFLICT (name) DO NOTHING;

-- 创建用户-团队多对多关系表
CREATE TABLE IF NOT EXISTS user_teams (
    user_id INTEGER NOT NULL,
    team_name VARCHAR(100) NOT NULL,
    team_role VARCHAR(20) NOT NULL DEFAULT 'team_member',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, team_name),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (team_name) REFERENCES teams(name) ON DELETE CASCADE
);

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_user_teams_user_id ON user_teams(user_id);
CREATE INDEX IF NOT EXISTS idx_user_teams_team_name ON user_teams(team_name);

-- 默认管理员加入默认管理组并拥有团队管理员权限
DO $$
DECLARE
    admin_user RECORD;
BEGIN
    FOR admin_user IN SELECT id FROM users WHERE role = 'sys_admin' LOOP
        INSERT INTO user_teams (user_id, team_name, team_role)
        VALUES (admin_user.id, 'admin_team', 'team_admin')
        ON CONFLICT DO NOTHING;
    END LOOP;
END $$;

-- Dify 平台配置表
CREATE TABLE IF NOT EXISTS dify_config (
    id SERIAL PRIMARY KEY,
    platform_url VARCHAR(255) NOT NULL,
    db_datasource VARCHAR(20) NOT NULL, -- 'mysql' 或 'postgres'
    db_host VARCHAR(255) NOT NULL,
    db_port INTEGER NOT NULL,
    db_user VARCHAR(100) NOT NULL,
    db_password VARCHAR(255) NOT NULL,
    enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- N8N 平台配置表
CREATE TABLE IF NOT EXISTS n8n_config (
    id SERIAL PRIMARY KEY,
    platform_url VARCHAR(255) NOT NULL,
    enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 服务配置表 (预留其他配置)
CREATE TABLE IF NOT EXISTS service_configs (
    id SERIAL PRIMARY KEY,
    service_type VARCHAR(50) NOT NULL,
    config_name VARCHAR(100) NOT NULL,
    config_data TEXT, -- JSON 格式存储配置
    enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 作业管理表
CREATE TABLE IF NOT EXISTS job (
    id SERIAL PRIMARY KEY,
    title VARCHAR(200) NOT NULL,
    content TEXT NOT NULL,
    created_by VARCHAR(100),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    status INTEGER DEFAULT 0, -- 状态 (整型: 0为停止, 1为运行)
    team_name VARCHAR(100), -- 所属团队，关联teams.name
    FOREIGN KEY (team_name) REFERENCES teams(name) ON DELETE SET NULL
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
    id SERIAL PRIMARY KEY,
    job_id VARCHAR(100) UNIQUE NOT NULL,
    last_id BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_execute_record_job_id ON execute_record(job_id);

-- dify_func 表 (兼容旧版本)
CREATE TABLE IF NOT EXISTS dify_func (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    app_id VARCHAR(100) NOT NULL,
    created_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_dify_func_name ON dify_func(name);
CREATE INDEX IF NOT EXISTS idx_dify_func_app_id ON dify_func(app_id);

-- 作业管理表 (预留，兼容旧版本)
CREATE TABLE IF NOT EXISTS jobs (
    id SERIAL PRIMARY KEY,
    job_name VARCHAR(100) NOT NULL,
    job_type VARCHAR(50),
    status VARCHAR(20) DEFAULT 'pending', -- 'pending', 'running', 'completed', 'failed'
    config TEXT, -- JSON 格式存储作业配置
    created_by INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL
);

-- 作业执行历史表 (预留)
CREATE TABLE IF NOT EXISTS job_executions (
    id SERIAL PRIMARY KEY,
    job_id INTEGER NOT NULL,
    status VARCHAR(20),
    start_time TIMESTAMP,
    end_time TIMESTAMP,
    result TEXT,
    error_message TEXT,
    FOREIGN KEY (job_id) REFERENCES jobs(id) ON DELETE CASCADE
);

-- 作业执行进度表
CREATE TABLE IF NOT EXISTS job_execution_progress (
    id SERIAL PRIMARY KEY,
    job_id INTEGER NOT NULL,
    projection_id INTEGER NOT NULL,

    -- 数据统计
    total_rows BIGINT DEFAULT 0,           -- 源表总行数
    pending_rows BIGINT DEFAULT 0,         -- 未加载的行数
    loading_rows BIGINT DEFAULT 0,         -- 正在加载的行数
    processing_rows BIGINT DEFAULT 0,      -- 正在处理的行数
    completed_rows BIGINT DEFAULT 0,       -- 已完成的行数
    success_rows BIGINT DEFAULT 0,         -- 成功的行数
    failed_rows BIGINT DEFAULT 0,          -- 失败的行数

    -- 时间戳
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    UNIQUE(job_id, projection_id),
    FOREIGN KEY(job_id) REFERENCES job(id) ON DELETE CASCADE
);

-- 创建索引以加快查询
CREATE INDEX IF NOT EXISTS idx_job_execution_progress_job_id ON job_execution_progress(job_id);
CREATE INDEX IF NOT EXISTS idx_job_execution_progress_updated_at ON job_execution_progress(updated_at);
