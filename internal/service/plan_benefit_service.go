package service

import (
	"github.com/google/uuid"
	"github.com/jordisetiawan/insurance-product-service/internal/dto"
	"github.com/jordisetiawan/insurance-product-service/internal/model"
	"github.com/jordisetiawan/insurance-product-service/internal/repository"
)

type PlanBenefitService interface {
	CreatePlanBenefit(req dto.CreatePlanBenefitRequest) (*model.PlanBenefit, error)
	GetPlanBenefits(page, limit int, search string) ([]model.PlanBenefit, int64, error)
	GetPlanBenefit(id string) (*model.PlanBenefit, error)
	UpdatePlanBenefit(id string, req dto.UpdatePlanBenefitRequest) (*model.PlanBenefit, error)
	DeletePlanBenefit(id string) error
}

type planBenefitService struct {
	repo repository.PlanBenefitRepository
}

func NewPlanBenefitService(repo repository.PlanBenefitRepository) PlanBenefitService {
	return &planBenefitService{repo}
}

func (s *planBenefitService) CreatePlanBenefit(
	req dto.CreatePlanBenefitRequest,
) (*model.PlanBenefit, error) {
	planID, err := uuid.Parse(req.PlanID)
	if err != nil {
		return nil, err
	}

	benefitID, err := uuid.Parse(req.BenefitID)
	if err != nil {
		return nil, err
	}

	planBenefit := &model.PlanBenefit{
		ID:            uuid.New(),
		PlanID:        planID,
		BenefitID:     benefitID,
		CoverageLimit: req.CoverageLimit,
		Notes:         req.Notes,
	}

	if err := s.repo.Create(planBenefit); err != nil {
		return nil, err
	}

	return planBenefit, nil
}

func (s *planBenefitService) GetPlanBenefits(page, limit int, search string) ([]model.PlanBenefit, int64, error) {
	return s.repo.FindAll(page, limit, search)
}

func (s *planBenefitService) GetPlanBenefit(id string) (*model.PlanBenefit, error) {
	return s.repo.FindByID(id)
}

func (s *planBenefitService) UpdatePlanBenefit(id string, req dto.UpdatePlanBenefitRequest) (*model.PlanBenefit, error) {
	planBenefit, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	planBenefit.CoverageLimit = req.CoverageLimit
	if req.Notes != "" {
		planBenefit.Notes = req.Notes
	}

	if err := s.repo.Update(planBenefit); err != nil {
		return nil, err
	}

	return planBenefit, nil
}

func (s *planBenefitService) DeletePlanBenefit(id string) error {
	return s.repo.Delete(id)
}
