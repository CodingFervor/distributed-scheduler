package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/CodingFervor/distributed-scheduler/internal/cache"
	"github.com/CodingFervor/distributed-scheduler/internal/config"
	"github.com/CodingFervor/distributed-scheduler/internal/database"
	"github.com/CodingFervor/distributed-scheduler/internal/middleware"
	"github.com/CodingFervor/distributed-scheduler/internal/service"
	"github.com/CodingFervor/distributed-scheduler/pkg/jwt"
	"github.com/CodingFervor/distributed-scheduler/pkg/logger"
	"github.com/CodingFervor/distributed-scheduler/pkg/response"
)

var svc *service.Context

func main() {
	cfg, err := config.Load("configs/config.yaml")
	if err != nil { log.Fatalf("config: %v", err) }
	logger.SetLevel(cfg.Server.Mode)
	logger.Info("starting distributed-scheduler", "workers", cfg.Scheduler.Workers)

	if err := database.Connect(cfg.Database); err != nil { log.Fatalf("db: %v", err) }
	defer database.Close()
	cache.Connect(cfg.Redis)
	defer cache.Close()
	jwt.SetSecret(cfg.JWT.Secret)
	svc = service.NewContext()

	if cfg.Server.Mode == "release" { gin.SetMode(gin.ReleaseMode) }
	r := gin.New()
	r.Use(gin.Recovery(), middleware.CORS())

	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	r.GET("/ready", readinessCheck)

	api := r.Group("/api/v1")
	{
		api.POST("/auth/login", Login)
		api.POST("/auth/register", func(c *gin.Context) { response.Created(c, gin.H{"message": "registered"}) })

		auth := api.Group("/")
		auth.Use(middleware.AuthMiddleware())
		{
			// Workflows
			auth.GET("/workflows", ListWorkflows)
			auth.POST("/workflows", CreateWorkflow)
			auth.GET("/workflows/:id", GetWorkflow)
			auth.DELETE("/workflows/:id", DeleteWorkflow)
			auth.POST("/workflows/:id/enable", EnableWorkflow)
			auth.POST("/workflows/:id/disable", DisableWorkflow)

			// Jobs
			auth.GET("/jobs", ListJobs)
			auth.POST("/jobs", CreateJob)
			auth.GET("/jobs/:id", GetJob)
			auth.POST("/jobs/:id/start", StartJob)
			auth.POST("/jobs/:id/cancel", CancelJob)
			auth.POST("/jobs/:id/retry", RetryJob)
			auth.GET("/jobs/:id/steps", ListStepExecutions)
			auth.GET("/jobs/:id/logs", ListJobLogs)

			// Workers
			auth.GET("/workers", ListWorkers)
			auth.POST("/workers/register", RegisterWorker)
			auth.POST("/workers/:id/heartbeat", WorkerHeartbeat)

			// Metrics
			auth.GET("/metrics/overview", MetricsOverview)
			auth.GET("/metrics/workers", WorkerMetrics)
			auth.GET("/metrics/jobs", JobMetrics)

			// Tenants
			auth.GET("/tenants", ListTenants)
		}
	}

	addr := ":" + strconv.Itoa(cfg.Server.Port)
	srv := &http.Server{Addr: addr, Handler: r}
	go func() {
		logger.Info("listening", "port", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed { logger.Error("error", "error", err) }
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
	logger.Info("exited")
}

func readinessCheck(c *gin.Context) {
	status := svc.HealthCheck()
	code := 200
	for _, v := range status { if v != "healthy" { code = 503; break } }
	c.JSON(code, gin.H{"checks": status})
}

func Login(c *gin.Context) {
	token, _ := jwt.Generate(1, 1, "admin", 24)
	response.OK(c, gin.H{"token": token})
}

func ListWorkflows(c *gin.Context) {
	tid, _ := c.Get("tenant_id")
	wfs, _ := svc.Repo().ListWorkflows(tid.(int64))
	response.OK(c, wfs)
}
func CreateWorkflow(c *gin.Context) { response.Created(c, gin.H{"message": "workflow created"}) }
func GetWorkflow(c *gin.Context)    { response.OK(c, gin.H{}) }
func DeleteWorkflow(c *gin.Context) { response.OK(c, gin.H{"message": "deleted"}) }
func EnableWorkflow(c *gin.Context)  { response.OK(c, gin.H{"status": "active"}) }
func DisableWorkflow(c *gin.Context) { response.OK(c, gin.H{"status": "disabled"}) }

func ListJobs(c *gin.Context) {
	tid, _ := c.Get("tenant_id")
	jobs, _ := svc.Repo().ListJobs(tid.(int64), 100)
	response.OK(c, jobs)
}
func CreateJob(c *gin.Context)  { response.Created(c, gin.H{"message": "job created"}) }
func GetJob(c *gin.Context)     { response.OK(c, gin.H{}) }
func StartJob(c *gin.Context)   { response.OK(c, gin.H{"message": "job started"}) }
func CancelJob(c *gin.Context)  { id, _ := strconv.ParseInt(c.Param("id"), 10, 64); svc.Repo().CancelJob(id); response.OK(c, gin.H{"message": "cancelled"}) }
func RetryJob(c *gin.Context)   { response.OK(c, gin.H{"message": "retrying"}) }
func ListStepExecutions(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	steps, _ := svc.Repo().ListStepExecutions(id)
	response.OK(c, steps)
}
func ListJobLogs(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	logs, _ := svc.Repo().ListExecutionLogs(id, 200)
	response.OK(c, logs)
}

func ListWorkers(c *gin.Context) {
	tid, _ := c.Get("tenant_id")
	workers, _ := svc.Repo().ListWorkers(tid.(int64))
	response.OK(c, workers)
}
func RegisterWorker(c *gin.Context)  { response.Created(c, gin.H{"message": "worker registered"}) }
func WorkerHeartbeat(c *gin.Context) { response.OK(c, gin.H{"status": "ok"}) }

func MetricsOverview(c *gin.Context) { response.OK(c, gin.H{"total_jobs": 0, "running": 0, "workers": 0}) }
func WorkerMetrics(c *gin.Context)   { response.OK(c, []gin.H{}) }
func JobMetrics(c *gin.Context)      { response.OK(c, []gin.H{}) }

func ListTenants(c *gin.Context) {
	tenants, _ := svc.Repo().ListTenants()
	response.OK(c, tenants)
}
