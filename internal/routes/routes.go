// internal/routes/routes.go
package routes

import (
	"college-booking-system/internal/controllers"
	"college-booking-system/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	// Initialize controllers
	authCtrl := controllers.NewAuthController()
	groundCtrl := controllers.NewGroundController()
	bookingCtrl := controllers.NewBookingController()

	// API group
	api := router.Group("/api")

	// Auth routes
	auth := api.Group("/auth")
	{
		auth.POST("/register", authCtrl.Register)
		auth.POST("/login", authCtrl.Login)
		auth.GET("/profile", middleware.AuthMiddleware(), authCtrl.GetProfile)
	}

	// Ground routes
	grounds := api.Group("/grounds")
	{
		// Public routes
		grounds.GET("", groundCtrl.GetAllGrounds)
		grounds.GET("/:id", groundCtrl.GetGroundByID)

		// Admin routes
		grounds.POST("", middleware.AuthMiddleware(), middleware.AdminMiddleware(), groundCtrl.CreateGround)
		grounds.PUT("/:id", middleware.AuthMiddleware(), middleware.AdminMiddleware(), groundCtrl.UpdateGround)
		grounds.DELETE("/:id", middleware.AuthMiddleware(), middleware.AdminMiddleware(), groundCtrl.DeleteGround)
	}

	// Booking routes
	bookings := api.Group("/bookings")
	{
		// User routes
		bookings.POST("", middleware.AuthMiddleware(), bookingCtrl.CreateBooking)
		bookings.GET("/my", middleware.AuthMiddleware(), bookingCtrl.GetUserBookings)
		bookings.PUT("/:id/cancel", middleware.AuthMiddleware(), bookingCtrl.CancelBooking)

		// Admin routes
		bookings.GET("", middleware.AuthMiddleware(), middleware.AdminMiddleware(), bookingCtrl.GetAllBookings)
		bookings.PUT("/:id/status", middleware.AuthMiddleware(), middleware.AdminMiddleware(), bookingCtrl.UpdateBookingStatus)
	}

	// 404 handler
	router.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{"error": "Route not found"})
	})
}