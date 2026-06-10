package database

import (
	"database/sql"
	"fmt"
	"time"
	_ "github.com/lib/pq"
	"github.com/CodingFervor/distributed-scheduler/internal/config"
	"github.com/CodingFervor/distributed-scheduler/pkg/logger"
)

var DB *sql.DB

func Connect(cfg config.DatabaseConfig) error {
	var err error
	DB, err = sql.Open("postgres", cfg.DSN())
	if err != nil { return fmt.Errorf("open db: %w", err) }
	DB.SetMaxOpenConns(25); DB.SetMaxIdleConns(10)
	DB.SetConnMaxLifetime(5 * time.Minute); DB.SetConnMaxIdleTime(2 * time.Minute)
	if err = DB.Ping(); err != nil { return fmt.Errorf("ping db: %w", err) }
	logger.Info("database connected", "host", cfg.Host)
	return nil
}

func Close() { if DB != nil { DB.Close() } }
