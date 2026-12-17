package router

import (
	"os"
	"strings"

	"task-schedule-server/config"
	"task-schedule-server/internal/common"
	"task-schedule-server/internal/handler"
	"task-schedule-server/internal/middleware"
	"task-schedule-server/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB, cfg *config.Config, schedUpdater service.ScheduleUpdater) *gin.Engine {
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	// Discard client-supplied forwarding headers unless the direct peer is trusted.
	var proxies []string
	if list := os.Getenv("TRUSTED_PROXY_CIDRS"); list != "" {
		for _, cidr := range strings.Split(list, ",") {
			proxies = append(proxies, strings.TrimSpace(cidr))
		}
	}
	r.RemoteIPHeaders = []string{"X-Forwarded-For"}
	if err := r.SetTrustedProxies(proxies); err != nil {
		panic("invalid TRUSTED_PROXY_CIDRS: " + err.Error())
	}
	r.Use(gin.Recovery())
	r.Use(middleware.Logger())
	r.Use(middleware.Cors())

	// Initialize Services
	telegramService := service.NewTelegramService()
	authService := service.NewAuthService(db, cfg, telegramService, schedUpdater)
	domainService := service.NewDomainService(db)
	todoService := service.NewTodoService(db)
	totpService := service.NewTotpService(db, cfg)
	notifyService := service.NewNotificationService(db, telegramService)
	apiMonitorService := service.NewApiMonitorService(db, telegramService)
	telegramBotService := service.NewTelegramBotService(db, telegramService, domainService, todoService, authService)

	// Initialize Handlers
	authHandler := handler.NewAuthHandler(authService)
	domainHandler := handler.NewDomainHandler(domainService)
	todoHandler := handler.NewTodoHandler(todoService)
	totpHandler := handler.NewTotpHandler(totpService)
	notifyHandler := handler.NewNotificationHandler(notifyService)
	apiMonitorHandler := handler.NewApiMonitorHandler(apiMonitorService)
	telegramWebhookHandler := handler.NewTelegramWebhookHandler(db, telegramBotService, telegramService)

	api := r.Group("/api")
	{
		// Health check
		api.GET("/health", func(c *gin.Context) {
			common.Success(c, gin.H{
				"status": "ok",
				"time":   "2026-11-18",
			})
		})

		// Public Auth routes
		authGroup := api.Group("/auth")
		{
			authGroup.POST("/register", authHandler.Register)
			authGroup.POST("/login", authHandler.Login)
		}

		// Public Telegram Webhook routes
		api.POST("/telegram/webhook", telegramWebhookHandler.HandleWebhook)
		api.POST("/telegram/webhook/:secret", telegramWebhookHandler.HandleWebhook)

		// Public TOTP view (no auth needed)
		publicGroup := api.Group("/public")
		{
			publicGroup.GET("/totp/:shareToken", totpHandler.GetPublicCode)
		}

		// Protected routes
		protected := api.Group("")
		protected.Use(middleware.JWTAuth(cfg.JWT.Secret))
		{
			// User profile
			protected.GET("/auth/profile", authHandler.GetProfile)
			protected.PUT("/auth/profile", authHandler.UpdateProfile)

			// Telegram Webhook sync
			protected.POST("/telegram/sync-webhook", telegramWebhookHandler.SyncWebhook)

			// Domains
			domains := protected.Group("/domains")
			{
				domains.GET("", domainHandler.List)
				domains.POST("", domainHandler.Create)
				domains.PUT("/:id", domainHandler.Update)
				domains.DELETE("/:id", domainHandler.Delete)
				domains.POST("/:id/check", domainHandler.Check)
			}

			// Todos
			todos := protected.Group("/todos")
			{
				todos.GET("/categories", todoHandler.ListCategories)
				todos.POST("/categories", todoHandler.CreateCategory)
				todos.DELETE("/categories/:id", todoHandler.DeleteCategory)

				todos.GET("", todoHandler.List)
				todos.POST("", todoHandler.Create)
				todos.PUT("/:id", todoHandler.Update)
				todos.PUT("/:id/done", todoHandler.MarkDone)
				todos.DELETE("/:id", todoHandler.Delete)
			}

			// TOTP
			totpGroup := protected.Group("/totp")
			{
				totpGroup.GET("", totpHandler.List)
				totpGroup.POST("", totpHandler.Create)
				totpGroup.PUT("/:id", totpHandler.Update)
				totpGroup.POST("/import", totpHandler.ImportGoogleAuth)
				totpGroup.PUT("/:id/share", totpHandler.ToggleShare)
				totpGroup.POST("/:id/regenerate-token", totpHandler.RegenerateShareToken)
				totpGroup.DELETE("/:id", totpHandler.Delete)
			}

			// API Monitors
			apiMonitors := protected.Group("/api-monitors")
			{
				apiMonitors.GET("", apiMonitorHandler.List)
				apiMonitors.POST("", apiMonitorHandler.Create)
				apiMonitors.POST("/test", apiMonitorHandler.TestDirect)
				apiMonitors.GET("/:id", apiMonitorHandler.Get)
				apiMonitors.PUT("/:id", apiMonitorHandler.Update)
				apiMonitors.DELETE("/:id", apiMonitorHandler.Delete)
				apiMonitors.POST("/:id/check", apiMonitorHandler.Check)
			}

			// Notification & Dashboard
			protected.POST("/notification/test", notifyHandler.TestTelegram)
			protected.GET("/notification/logs", notifyHandler.GetLogs)
			protected.DELETE("/notification/logs/:id", notifyHandler.DeleteLog)
			protected.GET("/dashboard/stats", notifyHandler.GetDashboardStats)
		}
	}

	return r
}
