package entities

import (
	"gorm.io/gorm"
	"time"
)

type BaseEntity struct {
	Id        uint `gorm:"primarykey" json:"id"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}
