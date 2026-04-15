-- DPilot 数据库初始化脚本
-- MySQL 数据库

-- 用户表
CREATE TABLE IF NOT EXISTS users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    role VARCHAR(20) NOT NULL DEFAULT 'user',
    email VARCHAR(100),
    must_change_password BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 创建索引
CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_users_role ON users(role);

-- 插入默认管理员账户 (用户名: admin, 密码: admin123)
-- 密码使用 bcrypt 加密
INSERT IGNORE INTO users (username, password, role, email, must_change_password)
VALUES ('admin', '$2a$10$VEQ.LqiBvywcWxPZdFL8musXWmORrN.OVAKvNhbsma6INbeU5Oqxa', 'sys_admin', 'admin@dpilot.com', TRUE);

-- 团队表
CREATE TABLE IF NOT EXISTS teams (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) UNIQUE NOT NULL,  -- 逻辑ID，唯一标识
    title VARCHAR(100) NOT NULL,         -- 显示名称，前端页面展示
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 创建默认管理组
INSERT IGNORE INTO teams (name, title) VALUES ('admin_team', 'Admin Team');

-- 创建用户-团队多对多关系表
CREATE TABLE IF NOT EXISTS user_teams (
    user_id INT NOT NULL,
    team_name VARCHAR(100) NOT NULL,
    team_role VARCHAR(20) NOT NULL DEFAULT 'team_member',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, team_name),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (team_name) REFERENCES teams(name) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 创建索引
CREATE INDEX idx_user_teams_user_id ON user_teams(user_id);
CREATE INDEX idx_user_teams_team_name ON user_teams(team_name);

-- 默认管理员加入默认管理组并拥有团队管理员权限
INSERT IGNORE INTO user_teams (user_id, team_name, team_role)
SELECT id, 'admin_team', 'team_admin' FROM users WHERE role = 'sys_admin';

-- Dify 平台配置表
CREATE TABLE IF NOT EXISTS dify_config (
    id INT AUTO_INCREMENT PRIMARY KEY,
    platform_url VARCHAR(255) NOT NULL,
    db_datasource VARCHAR(20) NOT NULL,
    db_host VARCHAR(255) NOT NULL,
    db_port INT NOT NULL,
    db_user VARCHAR(100) NOT NULL,
    db_password VARCHAR(255) NOT NULL,
    enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- N8N 平台配置表
CREATE TABLE IF NOT EXISTS n8n_config (
    id INT AUTO_INCREMENT PRIMARY KEY,
    platform_url VARCHAR(255) NOT NULL,
    enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 服务配置表 (预留其他配置)
CREATE TABLE IF NOT EXISTS service_configs (
    id INT AUTO_INCREMENT PRIMARY KEY,
    service_type VARCHAR(50) NOT NULL,
    config_name VARCHAR(100) NOT NULL,
    config_data TEXT,
    enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 作业管理表
CREATE TABLE IF NOT EXISTS job (
    id INT AUTO_INCREMENT PRIMARY KEY,
    title VARCHAR(200) NOT NULL,
    content TEXT NOT NULL,
    created_by VARCHAR(100),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    status INT DEFAULT 0, -- 状态 (整型: 0为停止, 1为运行)
    team_name VARCHAR(100), -- 所属团队，关联teams.name
    FOREIGN KEY (team_name) REFERENCES teams(name) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 创建索引以提高查询性能
CREATE INDEX idx_job_status ON job(status);
CREATE INDEX idx_job_created_by ON job(created_by);
CREATE INDEX idx_job_created_at ON job(created_at);
CREATE INDEX idx_job_title ON job(title);
CREATE INDEX idx_job_team_name ON job(team_name);
CREATE INDEX idx_job_team_status ON job(team_name, status);

-- 作业执行记录表
CREATE TABLE IF NOT EXISTS execute_record (
    id INT AUTO_INCREMENT PRIMARY KEY,
    job_id VARCHAR(100) UNIQUE NOT NULL,
    last_id BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 创建索引
CREATE INDEX idx_execute_record_job_id ON execute_record(job_id);

-- dify_func 表 (兼容旧版本)
CREATE TABLE IF NOT EXISTS dify_func (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    app_id VARCHAR(100) NOT NULL,
    created_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 创建索引
CREATE INDEX idx_dify_func_name ON dify_func(name);
CREATE INDEX idx_dify_func_app_id ON dify_func(app_id);

-- 作业管理表 (预留，兼容旧版本)
CREATE TABLE IF NOT EXISTS jobs (
    id INT AUTO_INCREMENT PRIMARY KEY,
    job_name VARCHAR(100) NOT NULL,
    job_type VARCHAR(50),
    status VARCHAR(20) DEFAULT 'pending',
    config TEXT,
    created_by INT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 作业执行历史表 (预留)
CREATE TABLE IF NOT EXISTS job_executions (
    id INT AUTO_INCREMENT PRIMARY KEY,
    job_id INT NOT NULL,
    status VARCHAR(20),
    start_time TIMESTAMP NULL,
    end_time TIMESTAMP NULL,
    result TEXT,
    error_message TEXT,
    FOREIGN KEY (job_id) REFERENCES jobs(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 作业执行进度表
CREATE TABLE IF NOT EXISTS job_execution_progress (
    id INT AUTO_INCREMENT PRIMARY KEY,
    job_id INT NOT NULL,
    projection_id INT NOT NULL,

    -- 数据统计
    total_rows BIGINT DEFAULT 0,
    pending_rows BIGINT DEFAULT 0,
    loading_rows BIGINT DEFAULT 0,
    processing_rows BIGINT DEFAULT 0,
    completed_rows BIGINT DEFAULT 0,
    success_rows BIGINT DEFAULT 0,
    failed_rows BIGINT DEFAULT 0,

    -- 时间戳
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    UNIQUE KEY uk_job_projection (job_id, projection_id),
    FOREIGN KEY (job_id) REFERENCES job(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 创建索引以加快查询
CREATE INDEX idx_job_execution_progress_job_id ON job_execution_progress(job_id);
CREATE INDEX idx_job_execution_progress_updated_at ON job_execution_progress(updated_at);
