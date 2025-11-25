// internal/services/ground_service.go
package services

import (
	"college-booking-system/internal/config"
	"college-booking-system/internal/models"
	"college-booking-system/pkg/utils"
	"errors"

	"github.com/lib/pq"
)

type GroundService struct{}

func NewGroundService() *GroundService {
	return &GroundService{}
}

func (s *GroundService) CreateGround(req models.CreateGroundRequest) (*models.Ground, error) {
	ground := models.Ground{
		ID:           utils.GenerateCUID(),
		Name:         req.Name,
		Location:     req.Location,
		Capacity:     req.Capacity,
		PricePerHour: req.PricePerHour,
		Amenities:    pq.StringArray(req.Amenities),
		Images:       pq.StringArray(req.Images),
		OpenTime:     req.OpenTime,
		CloseTime:    req.CloseTime,
		IsActive:     true,
	}

	if req.Description != "" {
		ground.Description = &req.Description
	}

	if err := config.DB.Create(&ground).Error; err != nil {
		return nil, errors.New("failed to create ground")
	}

	return &ground, nil
}

func (s *GroundService) GetAllGrounds() ([]models.Ground, error) {
	var grounds []models.Ground
	if err := config.DB.Where("is_active = ?", true).
		Order("created_at DESC").
		Find(&grounds).Error; err != nil {
		return nil, err
	}
	return grounds, nil
}

func (s *GroundService) GetGroundByID(id string) (*models.Ground, error) {
	var ground models.Ground
	err := config.DB.Preload("Bookings", "status IN ?", []string{"CONFIRMED", "PENDING"}).
		Where("id = ?", id).
		First(&ground).Error

	if err != nil {
		return nil, errors.New("ground not found")
	}

	return &ground, nil
}

func (s *GroundService) UpdateGround(id string, updates map[string]interface{}) (*models.Ground, error) {
	var ground models.Ground
	if err := config.DB.Where("id = ?", id).First(&ground).Error; err != nil {
		return nil, errors.New("ground not found")
	}

	if err := config.DB.Model(&ground).Updates(updates).Error; err != nil {
		return nil, errors.New("failed to update ground")
	}

	return &ground, nil
}

func (s *GroundService) DeleteGround(id string) error {
	var ground models.Ground
	if err := config.DB.Where("id = ?", id).First(&ground).Error; err != nil {
		return errors.New("ground not found")
	}

	if err := config.DB.Model(&ground).Update("is_active", false).Error; err != nil {
		return errors.New("failed to delete ground")
	}

	return nil
}