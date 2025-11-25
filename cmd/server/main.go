package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kshitijporwal/fundstransfer/internal/config"
	"github.com/kshitijporwal/fundstransfer/internal/db"
	"github.com/kshitijporwal/fundstransfer/internal/repository"
	"github.com/kshitijporwal/fundstransfer/internal/service"
	httprouter "github.com/kshitijporwal/fundstransfer/internal/transport/http/router"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	gormDB, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}
	sqlDB, err := gormDB.DB()
	if err != nil {
		log.Fatalf("db pool: %v", err)
	}
	defer sqlDB.Close()

	if err := db.RunMigrations(gormDB); err != nil {
		log.Fatalf("db migrate: %v", err)
	}

	repo := repository.New(gormDB)
	svc := service.New(repo)
	handler := httprouter.New(svc)

	server := &http.Server{
		Addr:              cfg.ServerAddr,
		Handler:           handler,
		ReadTimeout:       10 * time.Second,
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		<-ctx.Done()
		_ = server.Shutdown(context.Background())
	}()

	log.Printf("HTTP server listening on %s", cfg.ServerAddr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Printf("http server error: %v", err)
		os.Exit(1)
	}
}
