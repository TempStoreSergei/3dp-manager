package controller

import (
	"net/http"
	"strconv"

	"github.com/TempStoreSergei/3dp-manager/internal/service"
	"github.com/gin-gonic/gin"
)

type RotationController struct {
	rotationService *service.RotationService
}

func NewRotationController() *RotationController {
	return &RotationController{
		rotationService: service.NewRotationService(),
	}
}

func (ctrl *RotationController) RegisterRoutes(r *gin.RouterGroup) {
	rotation := r.Group("/rotation")
	{
		rotation.POST("/rotate-all", ctrl.RotateAll)
	}
}

func (ctrl *RotationController) RotateAll(c *gin.Context) {
	if err := ctrl.rotationService.PerformRotation(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Rotation completed successfully",
	})
}

func (ctrl *RotationController) GetRotationService() *service.RotationService {
	return ctrl.rotationService
}

func ParseID(s string) (uint, error) {
	id, err := strconv.ParseUint(s, 10, 32)
	return uint(id), err
}
