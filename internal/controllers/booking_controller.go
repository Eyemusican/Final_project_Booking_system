// internal/controllers/booking_controller.go
package controllers

import (
	"college-booking-system/internal/models"
	"college-booking-system/internal/services"

	"github.com/gin-gonic/gin"
)

type BookingController struct {
	service *services.BookingService
}

func NewBookingController() *BookingController {
	return &BookingController{
		service: services.NewBookingService(),
	}
}

func (ctrl *BookingController) CreateBooking(c *gin.Context) {
	user, _ := c.Get("user")
	userModel := user.(models.User)

	var req models.CreateBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "Missing required fields"})
		return
	}

	booking, err := ctrl.service.CreateBooking(userModel.ID, req)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(201, gin.H{
		"message": "Booking created successfully",
		"booking": booking,
	})
}

func (ctrl *BookingController) GetUserBookings(c *gin.Context) {
	user, _ := c.Get("user")
	userModel := user.(models.User)

	bookings, err := ctrl.service.GetUserBookings(userModel.ID)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"bookings": bookings})
}

func (ctrl *BookingController) GetAllBookings(c *gin.Context) {
	bookings, err := ctrl.service.GetAllBookings()
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"bookings": bookings})
}

func (ctrl *BookingController) UpdateBookingStatus(c *gin.Context) {
	id := c.Param("id")

	var req models.UpdateBookingStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "Invalid status"})
		return
	}

	booking, err := ctrl.service.UpdateBookingStatus(id, req.Status)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"message": "Booking status updated successfully",
		"booking": booking,
	})
}

func (ctrl *BookingController) CancelBooking(c *gin.Context) {
	user, _ := c.Get("user")
	userModel := user.(models.User)
	id := c.Param("id")

	booking, err := ctrl.service.CancelBooking(id, userModel.ID)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"message": "Booking cancelled successfully",
		"booking": booking,
	})
}