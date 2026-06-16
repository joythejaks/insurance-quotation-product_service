package repository

import (
	"github.com/jordisetiawan/insurance-product-service/internal/model"
	"gorm.io/gorm"
)

type PlanRepository interface {
	Create(plan *model.Plan) error
	FindAll(page, limit int, search string) ([]model.Plan, int64, error)
	FindByID(id string) (*model.Plan, error)
	Update(plan *model.Plan) error
	Delete(id string) error
}

type planRepository struct {
	db *gorm.DB
}

func NewPlanRepository(
	db *gorm.DB,
) PlanRepository {
	return &planRepository{
		db: db,
	}
}

func (r *planRepository) Create(plan *model.Plan) error {
	return r.db.Create(plan).Error
}

func (r *planRepository) FindAll(page, limit int, search string) ([]model.Plan, int64, error) {
	var plans []model.Plan
	var total int64

	query := r.db.Model(&model.Plan{}).Order("created_at desc")
	if search != "" {
		query = query.Where("code ILIKE ? OR name ILIKE ?", "%"+search+"%", "%"+search+"%")
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}
	err = query.Offset((page - 1) * limit).Limit(limit).Find(&plans).Error
	if err != nil {
		return nil, 0, err
	}

	return plans, total, nil
}

func (r *planRepository) FindByID(id string) (*model.Plan, error) {
	var plan model.Plan
	err := r.db.Where("id = ?", id).First(&plan).Error
	if err != nil {
		return nil, err
	}
	return &plan, nil
}

func (r *planRepository) Update(plan *model.Plan) error {
	return r.db.Save(plan).Error
}

func (r *planRepository) Delete(id string) error {
	return r.db.Delete(&model.Plan{}, "id = ?", id).Error
}
