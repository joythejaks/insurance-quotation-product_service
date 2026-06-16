package service

import (
	"github.com/google/uuid"
	"github.com/jordisetiawan/insurance-product-service/internal/dto"
	"github.com/jordisetiawan/insurance-product-service/internal/model"
	"github.com/jordisetiawan/insurance-product-service/internal/repository"
)

type BenefitService interface {
	CreateBenefit(req dto.CreateBenefitRequest) (*model.Benefit, error)
	GetBenefits(page, limit int, search string) ([]model.Benefit, int64, error)
	GetBenefit(id string) (*model.Benefit, error)
	UpdateBenefit(id string, req dto.UpdateBenefitRequest) (*model.Benefit, error)
	DeleteBenefit(id string) error
}

type benefitService struct {
	repo repository.BenefitRepository
}

func NewBenefitService(repo repository.BenefitRepository) BenefitService {
	return &benefitService{repo}
}

func (s *benefitService) CreateBenefit(
	req dto.CreateBenefitRequest,
) (*model.Benefit, error) {
	benefit := &model.Benefit{
		ID:          uuid.New(),
		Code:        req.Code,
		Name:        req.Name,
		Description: req.Description,
	}
	if err := s.repo.Create(benefit); err != nil {
		return nil, err
	}

	return benefit, nil
}

func (s *benefitService) GetBenefits(
	page,
	limit int,
	search string,
) ([]model.Benefit, int64, error) {
	return s.repo.FindAll(page, limit, search)
}

func (s *benefitService) GetBenefit(
	id string,
) (*model.Benefit, error) {
	return s.repo.FindByID(id)
}

func (s *benefitService) UpdateBenefit(
	id string,
	req dto.UpdateBenefitRequest,
) (*model.Benefit, error) {

	benefit, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		benefit.Name = req.Name
	}

	benefit.Description = req.Description

	if err := s.repo.Update(benefit); err != nil {
		return nil, err
	}

	return benefit, nil
}

func (s *benefitService) DeleteBenefit(
	id string,
) error {
	return s.repo.Delete(id)
}
