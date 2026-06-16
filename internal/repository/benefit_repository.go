package repository

import (
	"github.com/jordisetiawan/insurance-product-service/internal/model"
	"gorm.io/gorm"
)

type BenefitRepository interface {
	Create(benefit *model.Benefit) error
	FindAll(page, limit int, search string) ([]model.Benefit, int64, error)
	FindByID(id string) (*model.Benefit, error)
	Update(benefit *model.Benefit) error
	Delete(id string) error
}

type benefitRepository struct {
	db *gorm.DB
}

func NewBenefitRepository(
	db *gorm.DB,
) BenefitRepository {
	return &benefitRepository{
		db: db,
	}
}

func (r *benefitRepository) Create(benefit *model.Benefit) error {
	return r.db.Create(benefit).Error
}

func (r *benefitRepository) FindAll(page, limit int, search string) ([]model.Benefit, int64, error) {
	var benefits []model.Benefit
	var total int64

	query := r.db.Model(&model.Benefit{}).Order("created_at desc")
	if search != "" {
		query = query.Where("code ILIKE ? OR name ILIKE ?", "%"+search+"%", "%"+search+"%")
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}
	err = query.Offset((page - 1) * limit).Limit(limit).Find(&benefits).Error
	if err != nil {
		return nil, 0, err
	}

	return benefits, total, nil
}

func (r *benefitRepository) FindByID(id string) (*model.Benefit, error) {
	var benefit model.Benefit
	err := r.db.Where("id = ?", id).First(&benefit).Error
	if err != nil {
		return nil, err
	}
	return &benefit, nil
}

func (r *benefitRepository) Update(benefit *model.Benefit) error {
	return r.db.Save(benefit).Error
}

func (r *benefitRepository) Delete(id string) error {
	return r.db.Delete(&model.Benefit{}, "id = ?", id).Error
}
