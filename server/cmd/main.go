package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"task-schedule-server/config"
	"task-schedule-server/internal/model"
	"task-schedule-server/internal/router"
	"task-schedule-server/internal/scheduler"
	"task-schedule-server/internal/service"
)

func main() {
	log.Println("Starting Task Schedule Server...")

	// 1. Load config
	cfg, err := config.LoadConfig("")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 2. Initialize Database & run AutoMigrate
	db, err := model.InitDB(cfg)
	if err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}

	// 3. Initialize Services for Scheduler
	domainService := service.NewDomainService(db)
	telegramService := service.NewTelegramService()
	notifyService := service.NewNotificationService(db, telegramService)
	apiMonitorService := service.NewApiMonitorService(db, telegramService)

	// 4. Start Scheduler
	sched := scheduler.NewScheduler(db, cfg, domainService, notifyService, apiMonitorService)
	sched.Start()
	defer sched.Stop()

	// 5. Setup Router & Server
	r := router.SetupRouter(db, cfg, sched)
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	srv := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadTimeout:       15 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		// WHOIS and API monitor checks may take up to three minutes.
		WriteTimeout:   4 * time.Minute,
		IdleTimeout:    60 * time.Second,
		MaxHeaderBytes: 1 << 20, // 1MB
	}

	// 6. Run server in goroutine
	go func() {
		log.Printf("Server listening on http://localhost%s\n", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server listen failed: %v", err)
		}
	}()

	// 7. Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exiting successfully.")
}
