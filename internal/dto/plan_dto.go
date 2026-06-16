package dto

import "time"

type CreatePlanRequest struct {
	ProductID         string     `json:"product_id" binding:"required"`
	Code              string     `json:"code" binding:"required"`
	Name              string     `json:"name" binding:"required"`
	Description       string     `json:"description"`
	PremiumAmount     float64    `json:"premium_amount" binding:"required"`
	CurrencyCode      string     `json:"currency_code" binding:"required"`
	CoverageStartDate *time.Time `json:"coverage_start_date"`
	CoverageEndDate   *time.Time `json:"coverage_end_date"`
}

type UpdatePlanRequest struct {
	Name              string     `json:"name"`
	Description       string     `json:"description"`
	PremiumAmount     float64    `json:"premium_amount"`
	CoverageStartDate *time.Time `json:"coverage_start_date"`
	CoverageEndDate   *time.Time `json:"coverage_end_date"`
	IsActive          *bool      `json:"is_active"`
}

type PlanResponse struct {
	ID                string     `json:"id"`
	ProductID         string     `json:"product_id"`
	Code              string     `json:"code"`
	Name              string     `json:"name"`
	Description       string     `json:"description"`
	PremiumAmount     float64    `json:"premium_amount"`
	CurrencyCode      string     `json:"currency_code"`
	CoverageStartDate *time.Time `json:"coverage_start_date"`
	CoverageEndDate   *time.Time `json:"coverage_end_date"`
	IsActive          bool       `json:"is_active"`
}
