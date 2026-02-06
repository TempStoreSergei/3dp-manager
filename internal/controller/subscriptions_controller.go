package controller

import (
	"net/http"

	"github.com/TempStoreSergei/3dp-manager/internal/service"
	"github.com/gin-gonic/gin"
)

type SubscriptionsController struct {
	subscriptionsService *service.SubscriptionsService
}

func NewSubscriptionsController() *SubscriptionsController {
	return &SubscriptionsController{
		subscriptionsService: service.NewSubscriptionsService(),
	}
}

func (ctrl *SubscriptionsController) RegisterRoutes(r *gin.RouterGroup) {
	subs := r.Group("/subscriptions")
	{
		subs.GET("", ctrl.FindAll)
		subs.POST("", ctrl.Create)
		subs.DELETE("/:id", ctrl.Remove)
	}
}

func (ctrl *SubscriptionsController) FindAll(c *gin.Context) {
	subs, err := ctrl.subscriptionsService.FindAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, subs)
}

func (ctrl *SubscriptionsController) Create(c *gin.Context) {
	var body struct {
		Name string `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name required"})
		return
	}

	sub, err := ctrl.subscriptionsService.Create(body.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, sub)
}

func (ctrl *SubscriptionsController) Remove(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id required"})
		return
	}

	if err := ctrl.subscriptionsService.Remove(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true})
}
