package controller

import (
	"net/http"
	"strconv"

	"github.com/TempStoreSergei/3dp-manager/internal/model"
	"github.com/TempStoreSergei/3dp-manager/internal/service"
	"github.com/gin-gonic/gin"
)

type TunnelsController struct {
	tunnelsService *service.TunnelsService
}

func NewTunnelsController() *TunnelsController {
	return &TunnelsController{
		tunnelsService: service.NewTunnelsService(),
	}
}

func (ctrl *TunnelsController) RegisterRoutes(r *gin.RouterGroup) {
	tunnels := r.Group("/tunnels")
	{
		tunnels.GET("", ctrl.FindAll)
		tunnels.POST("", ctrl.Create)
		tunnels.POST("/:id/install", ctrl.Install)
		tunnels.DELETE("/:id", ctrl.Remove)
	}
}

func (ctrl *TunnelsController) FindAll(c *gin.Context) {
	tunnels, err := ctrl.tunnelsService.FindAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, tunnels)
}

func (ctrl *TunnelsController) Create(c *gin.Context) {
	var tunnel model.Tunnel
	if err := c.ShouldBindJSON(&tunnel); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := ctrl.tunnelsService.Create(&tunnel); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, tunnel)
}

func (ctrl *TunnelsController) Install(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	output, err := ctrl.tunnelsService.InstallScript(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"output":  output,
	})
}

func (ctrl *TunnelsController) Remove(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := ctrl.tunnelsService.Remove(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true})
}
