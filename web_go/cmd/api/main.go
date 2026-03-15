package main

import (
	"log"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"openclaw-web/internal/config"
	"openclaw-web/internal/db"
	"openclaw-web/internal/gitea"
	"openclaw-web/internal/handlers"
	"openclaw-web/internal/proxy"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	cfg := config.Load()

	dbPath := filepath.Join(cfg.RootDir, "data", "openclaw.db")
	if err := db.Init(dbPath); err != nil {
		log.Fatalf("Failed to init database: %v", err)
	}
	log.Printf("Database initialized: %s", dbPath)

	giteaClient := gitea.NewClient(cfg.GiteaURL, cfg.GiteaUser, cfg.GiteaPassword)

	gatewayProxy := proxy.NewGatewayProxy(cfg)
	gatewayHandler := handlers.NewGatewayHandler(gatewayProxy, cfg.RootDir, cfg.GiteaURL, cfg.GiteaUser, cfg.GiteaPassword, giteaClient)

	r := gin.Default()

	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	r.GET("/", func(c *gin.Context) {
		c.FileFromFS("/", gin.Dir("public", false))
	})

	r.GET("/api/gateway/health", gatewayHandler.Health)
	r.GET("/api/gateway/sessions", gatewayHandler.Sessions)
	r.GET("/api/gateway/session/:session_id", gatewayHandler.Session)
	r.GET("/api/gateway/tasks", gatewayHandler.Tasks)
	r.POST("/api/gateway/tasks", gatewayHandler.Tasks)
	r.GET("/api/gateway/workflow", gatewayHandler.Workflow)
	r.POST("/api/gateway/workflow", gatewayHandler.Workflow)
	r.GET("/api/gateway/workflow/:run_id", gatewayHandler.WorkflowStatus)
	r.GET("/api/gateway/agents", gatewayHandler.Agents)
	r.GET("/api/gateway/workflows", gatewayHandler.WorkflowRuns)
	r.GET("/api/gateway/workflow-run/:run_id", gatewayHandler.WorkflowRunDetail)
	r.DELETE("/api/gateway/workflow-run/:run_id", gatewayHandler.DeleteWorkflow)
	r.POST("/api/gateway/workflow-run/:run_id/retry/:stage", gatewayHandler.RetryStage)

	r.GET("/api/gateway/agents/capabilities", gatewayHandler.AgentCapabilities)
	r.GET("/api/gateway/agents/:agent_id/capability", gatewayHandler.AgentCapability)
	r.POST("/api/gateway/agents/:agent_id/capability", gatewayHandler.AgentCapability)
	r.DELETE("/api/gateway/agents/:agent_id/capability", gatewayHandler.AgentCapability)

	r.GET("/api/gitea/repos", gatewayHandler.GiteaRepos)
	r.GET("/api/gitea/repos/:owner/:repo/releases", gatewayHandler.GiteaReleases)
	r.GET("/api/gitea/repos/:owner/:repo/archive/:fmt", gatewayHandler.GiteaDownload)

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	log.Printf("Starting OpenClaw Gateway Proxy Server (Go)...")
	log.Printf("Gateway URL: %s", cfg.GatewayURL)
	log.Printf("WebSocket URL: %s", cfg.GatewayWS)
	log.Printf("Gitea URL: %s", cfg.GiteaURL)
	log.Printf("Server starting on port %s", cfg.Port)

	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
