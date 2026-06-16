package service

import (
	"github.com/google/uuid"
	"github.com/jordisetiawan/insurance-product-service/internal/dto"
	"github.com/jordisetiawan/insurance-product-service/internal/model"
	"github.com/jordisetiawan/insurance-product-service/internal/repository"
)

type ProductService interface {
	GetProducts(page, limit int, search string) ([]model.Product, int64, error)
	GetProduct(id string) (*model.Product, error)
	CreateProduct(req dto.CreateProductRequest) (*model.Product, error)
	UpdateProduct(id string, req dto.UpdateProductRequest) (*model.Product, error)
	DeleteProduct(id string) error
}

type productService struct {
	repo repository.ProductRepository
}

func NewProductService(
	repo repository.ProductRepository,
) ProductService {
	return &productService{
		repo: repo,
	}
}

func (s *productService) CreateProduct(
	req dto.CreateProductRequest,
) (*model.Product, error) {

	product := &model.Product{
		ID:          uuid.New(),
		Code:        req.Code,
		Name:        req.Name,
		Description: req.Description,
	}

	if err := s.repo.Create(product); err != nil {
		return nil, err
	}

	return product, nil
}

func (s *productService) GetProducts(
	page,
	limit int,
	search string,
) ([]model.Product, int64, error) {
	return s.repo.FindAll(page, limit, search)
}

func (s *productService) GetProduct(
	id string,
) (*model.Product, error) {
	return s.repo.FindByID(id)
}

func (s *productService) UpdateProduct(
	id string,
	req dto.UpdateProductRequest,
) (*model.Product, error) {

	product, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		product.Name = req.Name
	}

	product.Description = req.Description

	if err := s.repo.Update(product); err != nil {
		return nil, err
	}

	return product, nil
}

func (s *productService) DeleteProduct(
	id string,
) error {
	return s.repo.Delete(id)
}
