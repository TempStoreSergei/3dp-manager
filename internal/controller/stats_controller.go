package controller

import (
	"net/http"

	"github.com/TempStoreSergei/3dp-manager/internal/database"
	"github.com/TempStoreSergei/3dp-manager/internal/model"
	"github.com/TempStoreSergei/3dp-manager/internal/service"
	"github.com/gin-gonic/gin"
)

type StatsController struct {
	settingsService *service.SettingsService
}

func NewStatsController() *StatsController {
	return &StatsController{
		settingsService: service.NewSettingsService(),
	}
}

func (ctrl *StatsController) RegisterRoutes(r *gin.RouterGroup) {
	r.GET("/stats", ctrl.GetStats)
}

func (ctrl *StatsController) GetStats(c *gin.Context) {
	var subCount int64
	database.DB.Model(&model.Subscription{}).Count(&subCount)

	var domainCount int64
	database.DB.Model(&model.Domain{}).Count(&domainCount)

	var tunnelCount int64
	database.DB.Model(&model.Tunnel{}).Count(&tunnelCount)

	var activeTunnels int64
	database.DB.Model(&model.Tunnel{}).Where("is_installed = ?", true).Count(&activeTunnels)

	var inboundCount int64
	database.DB.Model(&model.Inbound{}).Count(&inboundCount)

	settings := ctrl.settingsService.GetAll()

	xuiURL, hasURL := settings["xui_url"]
	c.JSON(http.StatusOK, gin.H{
		"subscriptions":   subCount,
		"domains":         domainCount,
		"tunnels":         tunnelCount,
		"activeTunnels":   activeTunnels,
		"inbounds":        inboundCount,
		"rotationStatus":  settings["rotation_status"],
		"rotationInterval": settings["rotation_interval"],
		"lastRotation":    settings["last_rotation_timestamp"],
		"xuiHost":         settings["xui_host"],
		"xuiIP":           settings["xui_ip"],
		"xuiGeoCountry":   settings["xui_geo_country"],
		"xuiGeoFlag":      settings["xui_geo_flag"],
		"xuiConfigured":   hasURL && xuiURL != "",
	})
}
