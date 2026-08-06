package db

import (
	"context"
	"path/filepath"
	"time"

	c "stackbridge/internal/config"
	l "stackbridge/internal/logger"
	u "stackbridge/internal/utils"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func NewDbPool(ctx context.Context, dc *c.DatabaseConfig) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dc.ConnectionUrl())
	if err != nil {
		return nil, err
	}

	cfg.MaxConns = dc.MaxConns
	cfg.MinConns = dc.MinConns
	cfg.MaxConnLifetime = time.Duration(dc.MaxConnsLifetime) * time.Minute
	cfg.MaxConnIdleTime = time.Duration(dc.MaxConnsIdletime) * time.Minute
	cfg.HealthCheckPeriod = time.Duration(dc.HealthcheckPeriod) * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}

	db_c, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := pool.Ping(db_c); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

func RunMigrations(
	ctx context.Context, p *pgxpool.Pool, dc *c.DatabaseConfig,
) error {
	db := stdlib.OpenDBFromPool(p)
	defer db.Close()

	err := goose.SetDialect("postgres")
	if err != nil {
		return err
	}

	r, err := u.FindProjectRoot(ctx)
	if err != nil {
		return err
	}

	mp := filepath.Join(r, dc.MigrationsDir)
	l.Infof(ctx, "MigrationsDir: %s", mp)

	goose.UpContext(ctx, db, mp)
	return nil
}
