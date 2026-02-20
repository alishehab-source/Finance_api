package models

import (
	"time"

	"gorm.io/gorm"
)

type Expense struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	UserID      uint           `gorm:"not null;index" json:"user_id"`
	CategoryID  uint           `gorm:"not null;index" json:"category_id"`
	Category    Category       `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Amount      float64        `gorm:"not null" json:"amount"`
	Description string         `json:"description"`
	Date        time.Time      `gorm:"not null;index" json:"date"`
	CreatedAt   time.Time      `json:"updated_at"`
	UpdatedAt   time.Time      `json:"created_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}