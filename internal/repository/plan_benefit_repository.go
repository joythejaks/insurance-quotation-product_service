package repository

import (
	"github.com/jordisetiawan/insurance-product-service/internal/model"
	"gorm.io/gorm"
)

type PlanBenefitRepository interface {
	Create(planBenefit *model.PlanBenefit) error
	FindAll(page, limit int, search string) ([]model.PlanBenefit, int64, error)
	FindByID(id string) (*model.PlanBenefit, error)
	Update(planBenefit *model.PlanBenefit) error
	Delete(id string) error
}

type planBenefitRepository struct {
	db *gorm.DB
}

func NewPlanBenefitRepository(
	db *gorm.DB,
) PlanBenefitRepository {
	return &planBenefitRepository{
		db: db,
	}
}

func (r *planBenefitRepository) Create(planBenefit *model.PlanBenefit) error {
	return r.db.Create(planBenefit).Error
}

func (r *planBenefitRepository) FindAll(page, limit int, search string) ([]model.PlanBenefit, int64, error) {
	var planBenefits []model.PlanBenefit
	var total int64

	query := r.db.Model(&model.PlanBenefit{}).
		Preload("Plan").
		Preload("Benefit").
		Order("created_at desc")

	if search != "" {
		query = query.Where("notes ILIKE ?", "%"+search+"%")
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Offset((page - 1) * limit).Limit(limit).Find(&planBenefits).Error
	if err != nil {
		return nil, 0, err
	}

	return planBenefits, total, nil
}

func (r *planBenefitRepository) FindByID(id string) (*model.PlanBenefit, error) {
	var planBenefit model.PlanBenefit
	err := r.db.Preload("Plan").Preload("Benefit").Where("id = ?", id).First(&planBenefit).Error
	if err != nil {
		return nil, err
	}
	return &planBenefit, nil
}

func (r *planBenefitRepository) Update(planBenefit *model.PlanBenefit) error {
	return r.db.Save(planBenefit).Error
}

func (r *planBenefitRepository) Delete(id string) error {
	return r.db.Delete(&model.PlanBenefit{}, "id = ?", id).Error
}
