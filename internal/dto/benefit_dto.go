package dto

type CreateBenefitRequest struct {
	Code        string `json:"code" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

type UpdateBenefitRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type BenefitResponse struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
}
