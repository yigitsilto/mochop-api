package entities

import (
	"time"
)

type User struct {
	BaseEntity
	Email      string      `json:"email"`
	Password   string      `json:"password"`
	Role       string      `json:"role"`
	FirstName  string      `json:"first_name"`
	LastName   string      `json:"last_name"`
	Gender     string      `json:"gender"`
	ImagePath  string      `json:"image_path"`
	Birthday   time.Time   `json:"birthday"`
	VerifiedAt time.Time   `json:"verified_at"`
	Address    UserAddress `gorm:"foreignKey:UserId" json:"address"`
}

type UserAddress struct {
	BaseEntity
	UserId  uint   `json:"user_id"` // Foreign key
	Country string `json:"country"`
	City    string `json:"city"`
	Town    string `json:"town"`
}
