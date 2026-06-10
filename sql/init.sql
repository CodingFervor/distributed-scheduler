-- Distributed Scheduler - Database Schema
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE tenants (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    code VARCHAR(50) UNIQUE NOT NULL,
    plan VARCHAR(20) DEFAULT 'free',
    max_jobs INT DEFAULT 100,
    max_workers INT DEFAULT 10,
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants(id),
    username VARCHAR(50) NOT NULL,
    password VARCHAR(255) NOT NULL,
    name VARCHAR(100), email VARCHAR(100), phone VARCHAR(30),
    role VARCHAR(20) DEFAULT 'operator',
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(tenant_id, username)
);

-- 工作流定义
CREATE TABLE workflows (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants(id),
    name VARCHAR(200) NOT NULL,
    description TEXT,
    schedule VARCHAR(100),
    timezone VARCHAR(50) DEFAULT 'Asia/Shanghai',
    config JSONB NOT NULL,
    max_retries INT DEFAULT 3,
    timeout_seconds INT DEFAULT 300,
    priority INT DEFAULT 5 CHECK (priority BETWEEN 1 AND 10),
    status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active','paused','disabled')),
    created_by BIGINT REFERENCES users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(tenant_id, name)
);

-- 工作流步骤
CREATE TABLE workflow_steps (
    id BIGSERIAL PRIMARY KEY,
    workflow_id BIGINT NOT NULL REFERENCES workflows(id) ON DELETE CASCADE,
    name VARCHAR(200) NOT NULL,
    type VARCHAR(30) NOT NULL CHECK (type IN ('http','shell','sql','queue','function','sub_workflow','delay','condition')),
    config JSONB NOT NULL,
    depends_on JSONB,
    retry_count INT DEFAULT 0,
    timeout_seconds INT DEFAULT 60,
    condition_expr TEXT,
    on_failure VARCHAR(20) DEFAULT 'abort' CHECK (on_failure IN ('abort','skip','retry','rollback')),
    sort_order INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_steps_workflow ON workflow_steps(workflow_id);

-- 任务实例
CREATE TABLE jobs (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants(id),
    workflow_id BIGINT REFERENCES workflows(id),
    name VARCHAR(200) NOT NULL,
    type VARCHAR(30) NOT NULL CHECK (type IN ('workflow','http','shell','sql','function','one_time')),
    schedule VARCHAR(100),
    payload JSONB,
    priority INT DEFAULT 5 CHECK (priority BETWEEN 1 AND 10),
    max_retries INT DEFAULT 3,
    timeout_seconds INT DEFAULT 300,
    status VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending','queued','running','paused','completed','failed','cancelled','timeout')),
    progress INT DEFAULT 0,
    retry_count INT DEFAULT 0,
    error_message TEXT,
    result JSONB,
    scheduled_at TIMESTAMP,
    started_at TIMESTAMP,
    finished_at TIMESTAMP,
    next_run_at TIMESTAMP,
    worker_id VARCHAR(100),
    lock_until TIMESTAMP,
    created_by BIGINT REFERENCES users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_jobs_status ON jobs(status);
CREATE INDEX idx_jobs_tenant ON jobs(tenant_id);
CREATE INDEX idx_jobs_next_run ON jobs(next_run_at) WHERE status IN ('pending','queued');
CREATE INDEX idx_jobs_worker ON jobs(worker_id) WHERE status = 'running';

-- 步骤执行记录
CREATE TABLE step_executions (
    id BIGSERIAL PRIMARY KEY,
    job_id BIGINT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    step_id BIGINT NOT NULL REFERENCES workflow_steps(id),
    status VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending','running','completed','failed','skipped')),
    input JSONB,
    output JSONB,
    error_message TEXT,
    retry_count INT DEFAULT 0,
    started_at TIMESTAMP,
    finished_at TIMESTAMP,
    duration_ms INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_step_exec_job ON step_executions(job_id);

-- Worker节点
CREATE TABLE workers (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT REFERENCES tenants(id),
    worker_id VARCHAR(100) UNIQUE NOT NULL,
    hostname VARCHAR(200),
    ip_address VARCHAR(50),
    os VARCHAR(50),
    max_concurrent INT DEFAULT 10,
    current_load INT DEFAULT 0,
    tags JSONB,
    status VARCHAR(20) DEFAULT 'idle' CHECK (status IN ('idle','busy','offline','draining')),
    last_heartbeat TIMESTAMP,
    registered_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    total_executed BIGINT DEFAULT 0,
    total_failed BIGINT DEFAULT 0,
    avg_duration_ms DECIMAL(10,2) DEFAULT 0
);

-- 执行日志
CREATE TABLE execution_logs (
    id BIGSERIAL PRIMARY KEY,
    job_id BIGINT REFERENCES jobs(id) ON DELETE CASCADE,
    step_execution_id BIGINT REFERENCES step_executions(id),
    level VARCHAR(10) NOT NULL CHECK (level IN ('debug','info','warn','error')),
    message TEXT NOT NULL,
    metadata JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_exec_logs_job ON execution_logs(job_id);
CREATE INDEX idx_exec_logs_time ON execution_logs(created_at);

-- 调度统计 (按小时)
CREATE TABLE scheduler_metrics (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants(id),
    hour TIMESTAMP NOT NULL,
    jobs_created BIGINT DEFAULT 0,
    jobs_completed BIGINT DEFAULT 0,
    jobs_failed BIGINT DEFAULT 0,
    jobs_cancelled BIGINT DEFAULT 0,
    jobs_timeout BIGINT DEFAULT 0,
    total_duration_ms BIGINT DEFAULT 0,
    avg_duration_ms DECIMAL(10,2),
    max_concurrent_jobs INT DEFAULT 0,
    UNIQUE(tenant_id, hour)
);
CREATE INDEX idx_sched_metrics_hour ON scheduler_metrics(hour);
