// internal/models/models.go
package models

import (
	"time"

	"github.com/lib/pq"
)

type UserRole string

const (
	RoleUser       UserRole = "USER"
	RoleAdmin      UserRole = "ADMIN"
	RoleSuperAdmin UserRole = "SUPER_ADMIN"
)

type BookingStatus string

const (
	StatusPending   BookingStatus = "PENDING"
	StatusConfirmed BookingStatus = "CONFIRMED"
	StatusCancelled BookingStatus = "CANCELLED"
	StatusCompleted BookingStatus = "COMPLETED"
)

type User struct {
	ID        string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	Email     string    `gorm:"unique;not null" json:"email"`
	Username  string    `gorm:"unique;not null" json:"username"`
	Password  string    `gorm:"not null" json:"-"`
	FirstName string    `gorm:"not null" json:"firstName"`
	LastName  string    `gorm:"not null" json:"lastName"`
	Phone     *string   `json:"phone"`
	Role      UserRole  `gorm:"default:USER" json:"role"`
	IsActive  bool      `gorm:"default:true" json:"isActive"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updatedAt"`

	Bookings []Booking `gorm:"foreignKey:UserID" json:"bookings,omitempty"`
}

func (User) TableName() string {
	return "users"
}

type Ground struct {
	ID           string         `gorm:"primaryKey;type:varchar(36)" json:"id"`
	Name         string         `gorm:"not null" json:"name"`
	Description  *string        `json:"description"`
	Location     string         `gorm:"not null" json:"location"`
	Capacity     int            `gorm:"not null" json:"capacity"`
	PricePerHour float64        `gorm:"type:decimal(10,2);not null" json:"pricePerHour"`
	Amenities    pq.StringArray `gorm:"type:text[]" json:"amenities"`
	Images       pq.StringArray `gorm:"type:text[]" json:"images"`
	IsActive     bool           `gorm:"default:true" json:"isActive"`
	OpenTime     string         `gorm:"not null" json:"openTime"`
	CloseTime    string         `gorm:"not null" json:"closeTime"`
	CreatedAt    time.Time      `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt    time.Time      `gorm:"autoUpdateTime" json:"updatedAt"`

	Bookings     []Booking            `gorm:"foreignKey:GroundID" json:"bookings,omitempty"`
	Availability []GroundAvailability `gorm:"foreignKey:GroundID" json:"availability,omitempty"`
}

func (Ground) TableName() string {
	return "grounds"
}

type Booking struct {
	ID          string        `gorm:"primaryKey;type:varchar(36)" json:"id"`
	UserID      string        `gorm:"not null" json:"userId"`
	GroundID    string        `gorm:"not null" json:"groundId"`
	BookingDate time.Time     `gorm:"not null" json:"bookingDate"`
	StartTime   string        `gorm:"not null" json:"startTime"`
	EndTime     string        `gorm:"not null" json:"endTime"`
	Duration    int           `gorm:"not null" json:"duration"`
	TotalPrice  float64       `gorm:"type:decimal(10,2);not null" json:"totalPrice"`
	Status      BookingStatus `gorm:"default:PENDING" json:"status"`
	Notes       *string       `json:"notes"`
	CreatedAt   time.Time     `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt   time.Time     `gorm:"autoUpdateTime" json:"updatedAt"`

	User   User   `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Ground Ground `gorm:"foreignKey:GroundID" json:"ground,omitempty"`
}

func (Booking) TableName() string {
	return "bookings"
}

type GroundAvailability struct {
	ID        string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	GroundID  string    `gorm:"not null" json:"groundId"`
	Date      time.Time `gorm:"not null" json:"date"`
	StartTime string    `gorm:"not null" json:"startTime"`
	EndTime   string    `gorm:"not null" json:"endTime"`
	IsBlocked bool      `gorm:"default:false" json:"isBlocked"`
	Reason    *string   `json:"reason"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updatedAt"`

	Ground Ground `gorm:"foreignKey:GroundID" json:"ground,omitempty"`
}

func (GroundAvailability) TableName() string {
	return "ground_availability"
}

// DTO structs for requests/responses
type RegisterRequest struct {
	Email     string  `json:"email" binding:"required,email"`
	Username  string  `json:"username" binding:"required"`
	Password  string  `json:"password" binding:"required,min=6"`
	FirstName string  `json:"firstName" binding:"required"`
	LastName  string  `json:"lastName" binding:"required"`
	Phone     *string `json:"phone"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type CreateBookingRequest struct {
	GroundID    string `json:"groundId" binding:"required"`
	BookingDate string `json:"bookingDate" binding:"required"`
	StartTime   string `json:"startTime" binding:"required"`
	EndTime     string `json:"endTime" binding:"required"`
	Notes       string `json:"notes"`
}

type UpdateBookingStatusRequest struct {
	Status BookingStatus `json:"status" binding:"required"`
}

type CreateGroundRequest struct {
	Name         string   `json:"name" binding:"required"`
	Description  string   `json:"description"`
	Location     string   `json:"location" binding:"required"`
	Capacity     int      `json:"capacity" binding:"required,min=1"`
	PricePerHour float64  `json:"pricePerHour" binding:"required,gt=0"`
	Amenities    []string `json:"amenities"`
	Images       []string `json:"images"`
	OpenTime     string   `json:"openTime" binding:"required"`
	CloseTime    string   `json:"closeTime" binding:"required"`
}