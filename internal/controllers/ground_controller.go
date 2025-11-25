// internal/controllers/ground_controller.go
package controllers

import (
	"college-booking-system/internal/models"
	"college-booking-system/internal/services"

	"github.com/gin-gonic/gin"
)

type GroundController struct {
	service *services.GroundService
}

func NewGroundController() *GroundController {
	return &GroundController{
		service: services.NewGroundService(),
	}
}

func (ctrl *GroundController) CreateGround(c *gin.Context) {
	var req models.CreateGroundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "Missing required fields"})
		return
	}

	ground, err := ctrl.service.CreateGround(req)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(201, gin.H{
		"message": "Ground created successfully",
		"ground":  ground,
	})
}

func (ctrl *GroundController) GetAllGrounds(c *gin.Context) {
	grounds, err := ctrl.service.GetAllGrounds()
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"grounds": grounds})
}

func (ctrl *GroundController) GetGroundByID(c *gin.Context) {
	id := c.Param("id")
	ground, err := ctrl.service.GetGroundByID(id)
	if err != nil {
		c.JSON(404, gin.H{"error": "Ground not found"})
		return
	}

	c.JSON(200, gin.H{"ground": ground})
}

func (ctrl *GroundController) UpdateGround(c *gin.Context) {
	id := c.Param("id")
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request"})
		return
	}

	ground, err := ctrl.service.UpdateGround(id, updates)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"message": "Ground updated successfully",
		"ground":  ground,
	})
}

func (ctrl *GroundController) DeleteGround(c *gin.Context) {
	id := c.Param("id")
	if err := ctrl.service.DeleteGround(id); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "Ground deleted successfully"})
}