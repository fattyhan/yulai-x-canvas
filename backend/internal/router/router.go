package router

import (
	"strings"

	"yulai-canvas/backend/internal/config"
	"yulai-canvas/backend/internal/handler"

	"github.com/gin-gonic/gin"
)

func Setup(cfg *config.Config) *gin.Engine {
	r := gin.Default()
	_ = r.SetTrustedProxies([]string{"127.0.0.1", "::1"})

	// CORS
	r.Use(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/v1/gateway/") {
			c.Next()
			return
		}
		origin := c.GetHeader("Origin")
		if origin != "" && sameOrigin(origin, cfg.WebBaseURL) {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Credentials", "true")
		}
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Canvas-Gateway-Key-Id")
		c.Header("Vary", "Origin")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API v1
	v1 := r.Group("/api/v1")
	{
		promptHandler := handler.NewPromptHandler()
		authHandler := handler.NewAuthHandler(cfg)
		v1.GET("/prompts", promptHandler.List)
		v1.GET("/auth/gateway/start", authHandler.GatewayStart)
		v1.GET("/auth/gateway/callback", authHandler.GatewayCallback)
		v1.GET("/auth/me", authHandler.Me)
		v1.POST("/auth/logout", authHandler.Logout)
		v1.GET("/config/channels", authHandler.GatewayConfig)
		v1.Any("/gateway/*path", authHandler.GatewayProxy)
	}

	return r
}

func sameOrigin(origin string, allowed string) bool {
	return strings.TrimRight(origin, "/") == strings.TrimRight(allowed, "/")
}
