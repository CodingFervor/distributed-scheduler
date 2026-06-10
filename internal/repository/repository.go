package repository

import (
	"database/sql"
	"github.com/CodingFervor/distributed-scheduler/internal/model"
)

type Repository struct{ db *sql.DB }
func New(db *sql.DB) *Repository { return &Repository{db: db} }

func (r *Repository) ListWorkflows(tenantID int64) ([]model.Workflow, error) {
	rows, err := r.db.Query("SELECT id,tenant_id,name,description,schedule,timezone,max_retries,timeout_seconds,priority,status,created_at FROM workflows WHERE tenant_id=$1 ORDER BY id", tenantID)
	if err != nil { return nil, err }
	defer rows.Close()
	var items []model.Workflow
	for rows.Next() {
		var w model.Workflow
		rows.Scan(&w.ID, &w.TenantID, &w.Name, &w.Description, &w.Schedule, &w.Timezone, &w.MaxRetries, &w.TimeoutSeconds, &w.Priority, &w.Status, &w.CreatedAt)
		items = append(items, w)
	}
	return items, nil
}

func (r *Repository) CreateWorkflow(w *model.Workflow) error {
	return r.db.QueryRow("INSERT INTO workflows (tenant_id,name,description,schedule,timezone,config,max_retries,timeout_seconds,priority) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id",
		w.TenantID, w.Name, w.Description, w.Schedule, w.Timezone, w.Config, w.MaxRetries, w.TimeoutSeconds, w.Priority).Scan(&w.ID)
}

func (r *Repository) GetWorkflow(id int64) (*model.Workflow, error) {
	w := &model.Workflow{}
	err := r.db.QueryRow("SELECT id,tenant_id,name,description,schedule,timezone,config,max_retries,timeout_seconds,priority,status,created_at FROM workflows WHERE id=$1", id).
		Scan(&w.ID, &w.TenantID, &w.Name, &w.Description, &w.Schedule, &w.Timezone, &w.Config, &w.MaxRetries, &w.TimeoutSeconds, &w.Priority, &w.Status, &w.CreatedAt)
	return w, err
}

func (r *Repository) DeleteWorkflow(id int64) error {
	_, err := r.db.Exec("DELETE FROM workflows WHERE id=$1", id)
	return err
}

func (r *Repository) ListJobs(tenantID int64, limit int) ([]model.Job, error) {
	if limit <= 0 { limit = 100 }
	rows, err := r.db.Query("SELECT id,tenant_id,workflow_id,name,type,schedule,payload,priority,status,progress,error_message,started_at,finished_at,created_at FROM jobs WHERE tenant_id=$1 ORDER BY id DESC LIMIT $2", tenantID, limit)
	if err != nil { return nil, err }
	defer rows.Close()
	var items []model.Job
	for rows.Next() {
		var j model.Job
		rows.Scan(&j.ID, &j.TenantID, &j.WorkflowID, &j.Name, &j.Type, &j.Schedule, &j.Payload, &j.Priority, &j.Status, &j.Progress, &j.ErrorMessage, &j.StartedAt, &j.FinishedAt, &j.CreatedAt)
		items = append(items, j)
	}
	return items, nil
}

func (r *Repository) CreateJob(j *model.Job) error {
	return r.db.QueryRow("INSERT INTO jobs (tenant_id,workflow_id,name,type,schedule,payload,priority,max_retries,timeout_seconds) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id",
		j.TenantID, j.WorkflowID, j.Name, j.Type, j.Schedule, j.Payload, j.Priority, j.MaxRetries, j.TimeoutSeconds).Scan(&j.ID)
}

func (r *Repository) GetJob(id int64) (*model.Job, error) {
	j := &model.Job{}
	err := r.db.QueryRow("SELECT id,tenant_id,workflow_id,name,type,schedule,payload,priority,max_retries,timeout_seconds,status,progress,retry_count,error_message,result,started_at,finished_at,worker_id,created_at FROM jobs WHERE id=$1", id).
		Scan(&j.ID, &j.TenantID, &j.WorkflowID, &j.Name, &j.Type, &j.Schedule, &j.Payload, &j.Priority, &j.MaxRetries, &j.TimeoutSeconds, &j.Status, &j.Progress, &j.RetryCount, &j.ErrorMessage, &j.Result, &j.StartedAt, &j.FinishedAt, &j.WorkerID, &j.CreatedAt)
	return j, err
}

func (r *Repository) UpdateJobStatus(id int64, status string, progress int, errMsg string) error {
	_, err := r.db.Exec("UPDATE jobs SET status=$1, progress=$2, error_message=$3, updated_at=NOW() WHERE id=$4", status, progress, errMsg, id)
	return err
}

func (r *Repository) CancelJob(id int64) error {
	_, err := r.db.Exec("UPDATE jobs SET status='cancelled', finished_at=NOW() WHERE id=$1 AND status NOT IN ('completed','cancelled')", id)
	return err
}

func (r *Repository) ListWorkers(tenantID int64) ([]model.Worker, error) {
	rows, err := r.db.Query("SELECT id,tenant_id,worker_id,hostname,ip_address,max_concurrent,current_load,status,last_heartbeat,total_executed,total_failed FROM workers WHERE tenant_id=$1", tenantID)
	if err != nil { return nil, err }
	defer rows.Close()
	var items []model.Worker
	for rows.Next() {
		var w model.Worker
		rows.Scan(&w.ID, &w.TenantID, &w.WorkerID, &w.Hostname, &w.IPAddress, &w.MaxConcurrent, &w.CurrentLoad, &w.Status, &w.LastHeartbeat, &w.TotalExecuted, &w.TotalFailed)
		items = append(items, w)
	}
	return items, nil
}

func (r *Repository) ListStepExecutions(jobID int64) ([]model.StepExecution, error) {
	rows, err := r.db.Query("SELECT id,job_id,step_id,status,output,error_message,retry_count,started_at,finished_at,duration_ms FROM step_executions WHERE job_id=$1 ORDER BY id", jobID)
	if err != nil { return nil, err }
	defer rows.Close()
	var items []model.StepExecution
	for rows.Next() {
		var se model.StepExecution
		rows.Scan(&se.ID, &se.JobID, &se.StepID, &se.Status, &se.Output, &se.ErrorMessage, &se.RetryCount, &se.StartedAt, &se.FinishedAt, &se.DurationMs)
		items = append(items, se)
	}
	return items, nil
}

func (r *Repository) ListExecutionLogs(jobID int64, limit int) ([]model.ExecutionLog, error) {
	if limit <= 0 { limit = 200 }
	rows, err := r.db.Query("SELECT id,job_id,level,message,created_at FROM execution_logs WHERE job_id=$1 ORDER BY id DESC LIMIT $2", jobID, limit)
	if err != nil { return nil, err }
	defer rows.Close()
	var items []model.ExecutionLog
	for rows.Next() {
		var l model.ExecutionLog
		rows.Scan(&l.ID, &l.JobID, &l.Level, &l.Message, &l.CreatedAt)
		items = append(items, l)
	}
	return items, nil
}

func (r *Repository) ListTenants() ([]model.Tenant, error) {
	rows, err := r.db.Query("SELECT id,name,code,plan,max_jobs,max_workers,status FROM tenants ORDER BY id")
	if err != nil { return nil, err }
	defer rows.Close()
	var items []model.Tenant
	for rows.Next() {
		var t model.Tenant
		rows.Scan(&t.ID, &t.Name, &t.Code, &t.Plan, &t.MaxJobs, &t.MaxWorkers, &t.Status)
		items = append(items, t)
	}
	return items, nil
}
