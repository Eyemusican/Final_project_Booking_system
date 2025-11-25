// internal/services/booking_service.go
package services

import (
	"college-booking-system/internal/config"
	"college-booking-system/internal/models"
	"college-booking-system/pkg/utils"
	"errors"
	"strconv"
	"strings"
	"time"
)

type BookingService struct{}

func NewBookingService() *BookingService {
	return &BookingService{}
}

func (s *BookingService) CreateBooking(userID string, req models.CreateBookingRequest) (*models.Booking, error) {
	// Check if ground exists
	var ground models.Ground
	if err := config.DB.Where("id = ? AND is_active = ?", req.GroundID, true).First(&ground).Error; err != nil {
		return nil, errors.New("ground not found or inactive")
	}

	// Parse booking date
	bookingDate, err := time.Parse("2006-01-02", req.BookingDate)
	if err != nil {
		return nil, errors.New("invalid booking date format")
	}

	// Check for conflicts
	var existingBooking models.Booking
	err = config.DB.Where(`
		ground_id = ? AND 
		booking_date = ? AND 
		status IN (?, ?) AND
		((start_time <= ? AND end_time > ?) OR (start_time < ? AND end_time >= ?))`,
		req.GroundID, bookingDate, models.StatusPending, models.StatusConfirmed,
		req.StartTime, req.StartTime, req.EndTime, req.EndTime,
	).First(&existingBooking).Error

	if err == nil {
		return nil, errors.New("time slot already booked")
	}

	// Calculate duration and price
	startHour, _ := strconv.Atoi(strings.Split(req.StartTime, ":")[0])
	endHour, _ := strconv.Atoi(strings.Split(req.EndTime, ":")[0])
	duration := endHour - startHour
	totalPrice := ground.PricePerHour * float64(duration)

	// Create booking
	booking := models.Booking{
		ID:          utils.GenerateCUID(),
		UserID:      userID,
		GroundID:    req.GroundID,
		BookingDate: bookingDate,
		StartTime:   req.StartTime,
		EndTime:     req.EndTime,
		Duration:    duration,
		TotalPrice:  totalPrice,
		Status:      models.StatusPending,
	}

	if req.Notes != "" {
		booking.Notes = &req.Notes
	}

	if err := config.DB.Create(&booking).Error; err != nil {
		return nil, errors.New("failed to create booking")
	}

	// Load relations
	config.DB.Preload("Ground").First(&booking, "id = ?", booking.ID)

	return &booking, nil
}

func (s *BookingService) GetUserBookings(userID string) ([]models.Booking, error) {
	var bookings []models.Booking
	if err := config.DB.Preload("Ground").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&bookings).Error; err != nil {
		return nil, err
	}
	return bookings, nil
}

func (s *BookingService) GetAllBookings() ([]models.Booking, error) {
	var bookings []models.Booking
	if err := config.DB.Preload("User").Preload("Ground").
		Order("created_at DESC").
		Find(&bookings).Error; err != nil {
		return nil, err
	}
	return bookings, nil
}

func (s *BookingService) UpdateBookingStatus(id string, status models.BookingStatus) (*models.Booking, error) {
	var booking models.Booking
	if err := config.DB.Where("id = ?", id).First(&booking).Error; err != nil {
		return nil, errors.New("booking not found")
	}

	if err := config.DB.Model(&booking).Update("status", status).Error; err != nil {
		return nil, errors.New("failed to update booking status")
	}

	return &booking, nil
}

func (s *BookingService) CancelBooking(id, userID string) (*models.Booking, error) {
	var booking models.Booking
	if err := config.DB.Where("id = ?", id).First(&booking).Error; err != nil {
		return nil, errors.New("booking not found")
	}

	if booking.UserID != userID {
		return nil, errors.New("unauthorized to cancel this booking")
	}

	if booking.Status == models.StatusCompleted {
		return nil, errors.New("cannot cancel completed booking")
	}

	if err := config.DB.Model(&booking).Update("status", models.StatusCancelled).Error; err != nil {
		return nil, errors.New("failed to cancel booking")
	}

	return &booking, nil
}