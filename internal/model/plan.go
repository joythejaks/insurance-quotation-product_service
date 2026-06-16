package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Plan struct {
	ID                uuid.UUID      `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	ProductID         uuid.UUID      `gorm:"type:uuid;not null" json:"product_id"`
	Code              string         `gorm:"size:50;not null" json:"code"`
	Name              string         `gorm:"size:255;not null" json:"name"`
	Description       string         `json:"description"`
	PremiumAmount     float64        `gorm:"type:numeric(18,2);not null" json:"premium_amount"`
	CurrencyCode      string         `gorm:"size:3;not null" json:"currency_code"`
	CoverageStartDate *time.Time     `gorm:"type:date" json:"coverage_start_date"`
	CoverageEndDate   *time.Time     `gorm:"type:date" json:"coverage_end_date"`
	IsActive          bool           `gorm:"default:true" json:"is_active"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Plan) TableName() string {
	return "plans"
}
