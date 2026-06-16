package model

import (
	"time"

	"github.com/google/uuid"
)

type PlanBenefit struct {
	ID            uuid.UUID `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	PlanID        uuid.UUID `gorm:"type:uuid;not null" json:"plan_id"`
	BenefitID     uuid.UUID `gorm:"type:uuid;not null" json:"benefit_id"`
	CoverageLimit float64   `gorm:"type:numeric(18,2)" json:"coverage_limit"`
	Notes         string    `gorm:"type:text" json:"notes"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	// Relationships
	Plan    Plan    `gorm:"foreignKey:PlanID" json:"plan,omitempty"`
	Benefit Benefit `gorm:"foreignKey:BenefitID" json:"benefit,omitempty"`
}

func (PlanBenefit) TableName() string {
	return "plan_benefits"
}
