package dto

type CreatePlanBenefitRequest struct {
	PlanID        string  `json:"plan_id" binding:"required"`
	BenefitID     string  `json:"benefit_id" binding:"required"`
	CoverageLimit float64 `json:"coverage_limit"`
	Notes         string  `json:"notes"`
}

type UpdatePlanBenefitRequest struct {
	CoverageLimit float64 `json:"coverage_limit"`
	Notes         string  `json:"notes"`
}

type PlanBenefitResponse struct {
	ID            string  `json:"id"`
	PlanID        string  `json:"plan_id"`
	BenefitID     string  `json:"benefit_id"`
	CoverageLimit float64 `json:"coverage_limit"`
	Notes         string  `json:"notes"`
}
