package main

import (
	"context"
	"os/signal"

	_ "stackbridge/docs"
	api "stackbridge/internal/api"
	c "stackbridge/internal/config"
	db "stackbridge/internal/db"
	l "stackbridge/internal/logger"
	r "stackbridge/internal/repository"
	s "stackbridge/internal/server"
	"syscall"
)

// @title           Stackbridge Subscription API
// @version         1.0
// @description     This is a production-grade subscription manager API server.
// @host            localhost:8080
// @BasePath        /api
func main() {
	// Root context
	ctx, cancel := signal.NotifyContext(
		context.Background(), syscall.SIGINT, syscall.SIGTERM,
	)
	defer cancel()

	// Read config
	cfg, err := c.Get(ctx)
	if err != nil {
		l.Fatalf(ctx, "Config initialization failed: %v", err)
	}

	// Create db pool
	p, err := db.NewDbPool(ctx, &cfg.Database)
	if err != nil {
		l.Fatalf(ctx, "Database initialization failed: %v", err)
	}
	defer p.Close()

	// Run migrations
	if err := db.RunMigrations(ctx, p, &cfg.Database); err != nil {
		l.Fatalf(ctx, "Database migration failed: %v", err)
	}

	// Create repo, handler and setup router
	s_repo := r.NewSubscriptionsRepository(p)
	subscriptions_h := api.NewSubscriptionsHandler(s_repo)
	h := api.SetupRouter(ctx, subscriptions_h)

	// Start server
	s.Serve(ctx, cancel, h, cfg)
}
