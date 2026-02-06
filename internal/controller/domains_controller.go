package controller

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/TempStoreSergei/3dp-manager/internal/service"
	"github.com/gin-gonic/gin"
)

type DomainsController struct {
	domainsService *service.DomainsService
}

func NewDomainsController() *DomainsController {
	return &DomainsController{
		domainsService: service.NewDomainsService(),
	}
}

func (ctrl *DomainsController) RegisterRoutes(r *gin.RouterGroup) {
	domains := r.Group("/domains")
	{
		domains.GET("", ctrl.FindAll)
		domains.GET("/:id", ctrl.FindOne)
		domains.POST("", ctrl.Create)
		domains.POST("/upload", ctrl.Upload)
		domains.DELETE("/all", ctrl.RemoveAll)
		domains.DELETE("/:id", ctrl.Remove)
	}
}

func (ctrl *DomainsController) FindAll(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	result, err := ctrl.domainsService.FindAll(page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (ctrl *DomainsController) FindOne(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	domain, err := ctrl.domainsService.FindOne(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}

	c.JSON(http.StatusOK, domain)
}

func (ctrl *DomainsController) Create(c *gin.Context) {
	var body struct {
		Name string `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name required"})
		return
	}

	domain, err := ctrl.domainsService.Create(body.Name)
	if err != nil {
		errMsg := err.Error()
		if strings.Contains(errMsg, "already exists") {
			c.JSON(http.StatusConflict, gin.H{"error": errMsg})
		} else if strings.Contains(errMsg, "invalid domain") || strings.Contains(errMsg, "cannot be empty") {
			c.JSON(http.StatusBadRequest, gin.H{"error": errMsg})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": errMsg})
		}
		return
	}

	c.JSON(http.StatusCreated, domain)
}

func (ctrl *DomainsController) Upload(c *gin.Context) {
	var body struct {
		Domains []string `json:"domains" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "domains array required"})
		return
	}

	count, err := ctrl.domainsService.CreateMany(body.Domains)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"count": count})
}

func (ctrl *DomainsController) Remove(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := ctrl.domainsService.Remove(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (ctrl *DomainsController) RemoveAll(c *gin.Context) {
	if err := ctrl.domainsService.RemoveAll(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true})
}
