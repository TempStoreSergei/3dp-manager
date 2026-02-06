package main

import (
	"fmt"
	"log"
	"time"

	"github.com/TempStoreSergei/3dp-manager/internal/config"
	"github.com/TempStoreSergei/3dp-manager/internal/controller"
	"github.com/TempStoreSergei/3dp-manager/internal/database"
	"github.com/TempStoreSergei/3dp-manager/internal/middleware"
	"github.com/gin-gonic/gin"
	"github.com/robfig/cron/v3"
)

func main() {
	cfg := config.Load()

	if !cfg.Debug {
		gin.SetMode(gin.ReleaseMode)
	}

	database.Init(cfg.DBPath, cfg.Debug)
	middleware.InitJWT(cfg.Secret)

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

	r.Use(middleware.AuthRequired())

	r.Static("/assets", cfg.WebPath+"/assets")
	r.LoadHTMLGlob(cfg.WebPath + "/html/*")

	r.GET("/", func(c *gin.Context) {
		c.HTML(200, "index.html", nil)
	})
	r.GET("/login", func(c *gin.Context) {
		c.HTML(200, "login.html", nil)
	})

	api := r.Group("/api")

	authCtrl := controller.NewAuthController()
	settingsCtrl := controller.NewSettingsController()
	domainsCtrl := controller.NewDomainsController()
	subsCtrl := controller.NewSubscriptionsController()
	rotationCtrl := controller.NewRotationController()
	tunnelsCtrl := controller.NewTunnelsController()
	clientCtrl := controller.NewClientController()
	statsCtrl := controller.NewStatsController()
	terminalCtrl := controller.NewTerminalController()

	authCtrl.RegisterRoutes(api)
	settingsCtrl.RegisterRoutes(api)
	domainsCtrl.RegisterRoutes(api)
	subsCtrl.RegisterRoutes(api)
	rotationCtrl.RegisterRoutes(api)
	tunnelsCtrl.RegisterRoutes(api)
	statsCtrl.RegisterRoutes(api)
	clientCtrl.RegisterRoutes(r)
	terminalCtrl.RegisterRoutes(r)

	c := cron.New()
	rotationService := rotationCtrl.GetRotationService()
	c.AddFunc("@every 1m", func() {
		rotationService.HandleTicker()
	})
	c.Start()

	log.Printf("3DP-Manager starting on port %d", cfg.Port)
	log.Printf("Database: %s", cfg.DBPath)
	log.Printf("Web assets: %s", cfg.WebPath)
	log.Printf("Rotation cron: every 1 minute (checks interval)")
	log.Printf("Server time: %s", time.Now().Format(time.RFC3339))

	if err := r.Run(fmt.Sprintf(":%d", cfg.Port)); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
