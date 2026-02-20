package models

import (
	"time"

	"gorm.io/gorm"
)

type Category struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string		 `gorm:"not null" json:"name"`	
	UserID    uint			 `gorm:"not null;index" json:"user_id"`
	Icon      string		 `json:"icon"`
	CreatedAt time.Time		 `json:"created_at"`
	UpdatedAt time.Time		 `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"` 
}