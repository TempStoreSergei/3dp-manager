package controller

import (
	"net/http"

	"github.com/TempStoreSergei/3dp-manager/internal/service"
	"github.com/gin-gonic/gin"
)

type SettingsController struct {
	settingsService *service.SettingsService
}

func NewSettingsController() *SettingsController {
	return &SettingsController{
		settingsService: service.NewSettingsService(),
	}
}

func (ctrl *SettingsController) RegisterRoutes(r *gin.RouterGroup) {
	settings := r.Group("/settings")
	{
		settings.GET("", ctrl.GetAll)
		settings.POST("", ctrl.Save)
		settings.POST("/check", ctrl.CheckConnection)
	}
}

func (ctrl *SettingsController) GetAll(c *gin.Context) {
	settings := ctrl.settingsService.GetAll()
	c.JSON(http.StatusOK, settings)
}

func (ctrl *SettingsController) Save(c *gin.Context) {
	var data map[string]string
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid data"})
		return
	}

	if err := ctrl.settingsService.Save(data); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (ctrl *SettingsController) CheckConnection(c *gin.Context) {
	var body struct {
		XuiURL      string `json:"xui_url" binding:"required"`
		XuiLogin    string `json:"xui_login" binding:"required"`
		XuiPassword string `json:"xui_password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "url, login and password required"})
		return
	}

	success := ctrl.settingsService.CheckXUIConnection(body.XuiURL, body.XuiLogin, body.XuiPassword)
	c.JSON(http.StatusOK, gin.H{"success": success})
}
