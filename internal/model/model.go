package model

import "time"

type Tenant struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	Code       string    `json:"code"`
	Plan       string    `json:"plan"`
	MaxJobs    int       `json:"max_jobs"`
	MaxWorkers int       `json:"max_workers"`
	Status     string    `json:"status"`
}

type User struct {
	ID int64 `json:"id"`; TenantID int64 `json:"tenant_id"`; Username string `json:"username"`
	Password string `json:"-"`; Name string `json:"name"`; Role string `json:"role"`; Status string `json:"status"`
}

type Workflow struct {
	ID             int64     `json:"id"`
	TenantID       int64     `json:"tenant_id"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	Schedule       string    `json:"schedule"`
	Timezone       string    `json:"timezone"`
	Config         string    `json:"config"`
	MaxRetries     int       `json:"max_retries"`
	TimeoutSeconds int       `json:"timeout_seconds"`
	Priority       int       `json:"priority"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}

type WorkflowStep struct {
	ID             int64  `json:"id"`
	WorkflowID     int64  `json:"workflow_id"`
	Name           string `json:"name"`
	Type           string `json:"type"`
	Config         string `json:"config"`
	DependsOn      string `json:"depends_on"`
	RetryCount     int    `json:"retry_count"`
	TimeoutSeconds int    `json:"timeout_seconds"`
	ConditionExpr  string `json:"condition_expr"`
	OnFailure      string `json:"on_failure"`
	SortOrder      int    `json:"sort_order"`
}

type Job struct {
	ID             int64      `json:"id"`
	TenantID       int64      `json:"tenant_id"`
	WorkflowID     *int64     `json:"workflow_id"`
	Name           string     `json:"name"`
	Type           string     `json:"type"`
	Schedule       string     `json:"schedule"`
	Payload        string     `json:"payload"`
	Priority       int        `json:"priority"`
	MaxRetries     int        `json:"max_retries"`
	TimeoutSeconds int        `json:"timeout_seconds"`
	Status         string     `json:"status"`
	Progress       int        `json:"progress"`
	RetryCount     int        `json:"retry_count"`
	ErrorMessage   string     `json:"error_message"`
	Result         string     `json:"result"`
	ScheduledAt    *time.Time `json:"scheduled_at"`
	StartedAt      *time.Time `json:"started_at"`
	FinishedAt     *time.Time `json:"finished_at"`
	NextRunAt      *time.Time `json:"next_run_at"`
	WorkerID       string     `json:"worker_id"`
	CreatedAt      time.Time  `json:"created_at"`
}

type Worker struct {
	ID             int64      `json:"id"`
	TenantID       int64      `json:"tenant_id"`
	WorkerID       string     `json:"worker_id"`
	Hostname       string     `json:"hostname"`
	IPAddress      string     `json:"ip_address"`
	MaxConcurrent  int        `json:"max_concurrent"`
	CurrentLoad    int        `json:"current_load"`
	Tags           string     `json:"tags"`
	Status         string     `json:"status"`
	LastHeartbeat  *time.Time `json:"last_heartbeat"`
	TotalExecuted  int64      `json:"total_executed"`
	TotalFailed    int64      `json:"total_failed"`
}

type StepExecution struct {
	ID             int64      `json:"id"`
	JobID          int64      `json:"job_id"`
	StepID         int64      `json:"step_id"`
	Status         string     `json:"status"`
	Input          string     `json:"input"`
	Output         string     `json:"output"`
	ErrorMessage   string     `json:"error_message"`
	RetryCount     int        `json:"retry_count"`
	StartedAt      *time.Time `json:"started_at"`
	FinishedAt     *time.Time `json:"finished_at"`
	DurationMs     int        `json:"duration_ms"`
}

type ExecutionLog struct {
	ID        int64     `json:"id"`
	JobID     int64     `json:"job_id"`
	Level     string    `json:"level"`
	Message   string    `json:"message"`
	Metadata  string    `json:"metadata"`
	CreatedAt time.Time `json:"created_at"`
}
