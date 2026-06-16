package service

import (
	"github.com/google/uuid"
	"github.com/jordisetiawan/insurance-product-service/internal/dto"
	"github.com/jordisetiawan/insurance-product-service/internal/model"
	"github.com/jordisetiawan/insurance-product-service/internal/repository"
)

type PlanService interface {
	CreatePlan(req dto.CreatePlanRequest) (*model.Plan, error)
	GetPlans(page, limit int, search string) ([]model.Plan, int64, error)
	GetPlan(id string) (*model.Plan, error)
	UpdatePlan(id string, req dto.UpdatePlanRequest) (*model.Plan, error)
	DeletePlan(id string) error
}

type planService struct {
	repo repository.PlanRepository
}

func NewPlanService(repo repository.PlanRepository) PlanService {
	return &planService{repo}
}

func (s *planService) CreatePlan(
	req dto.CreatePlanRequest,
) (*model.Plan, error) {
	productID, err := uuid.Parse(req.ProductID)
	if err != nil {
		return nil, err
	}

	plan := &model.Plan{
		ID:                uuid.New(),
		ProductID:         productID,
		Code:              req.Code,
		Name:              req.Name,
		Description:       req.Description,
		PremiumAmount:     req.PremiumAmount,
		CurrencyCode:      req.CurrencyCode,
		CoverageStartDate: req.CoverageStartDate,
		CoverageEndDate:   req.CoverageEndDate,
		IsActive:          true,
	}
	if err := s.repo.Create(plan); err != nil {
		return nil, err
	}

	return plan, nil
}

func (s *planService) GetPlans(
	page,
	limit int,
	search string,
) ([]model.Plan, int64, error) {
	return s.repo.FindAll(page, limit, search)
}

func (s *planService) GetPlan(
	id string,
) (*model.Plan, error) {
	return s.repo.FindByID(id)
}

func (s *planService) UpdatePlan(
	id string,
	req dto.UpdatePlanRequest,
) (*model.Plan, error) {

	plan, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		plan.Name = req.Name
	}
	if req.Description != "" {
		plan.Description = req.Description
	}
	if req.PremiumAmount != 0 {
		plan.PremiumAmount = req.PremiumAmount
	}
	if req.IsActive != nil {
		plan.IsActive = *req.IsActive
	}
	plan.CoverageStartDate = req.CoverageStartDate
	plan.CoverageEndDate = req.CoverageEndDate

	if err := s.repo.Update(plan); err != nil {
		return nil, err
	}

	return plan, nil
}

func (s *planService) DeletePlan(id string) error {
	return s.repo.Delete(id)
}
