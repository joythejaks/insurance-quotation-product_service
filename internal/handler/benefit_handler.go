package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jordisetiawan/insurance-product-service/internal/dto"
	"github.com/jordisetiawan/insurance-product-service/internal/service"
	"github.com/jordisetiawan/insurance-product-service/internal/utils"
	"gorm.io/gorm"
)

type BenefitHandler struct {
	service service.BenefitService
}

func NewBenefitHandler(
	service service.BenefitService,
) *BenefitHandler {
	return &BenefitHandler{
		service: service,
	}
}

// @Summary Get all benefits
// @Tags Benefits
// @Security BearerAuth
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Param search query string false "Search by name or code"
// @Success 200 {object} utils.APIResponse{data=map[string]interface{}}
// @Router /benefits [get]
func (h *BenefitHandler) GetBenefits(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	search := c.Query("search")

	benefits, total, err := h.service.GetBenefits(page, limit, search)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch benefits", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Benefits fetched successfully", gin.H{
		"benefits": benefits,
		"meta": gin.H{
			"total": total,
			"page":  page,
			"limit": limit,
		},
	})
}

// @Summary Get a single benefit
// @Tags Benefits
// @Security BearerAuth
// @Param id path string true "Benefit ID"
// @Success 200 {object} utils.APIResponse{data=model.Benefit}
// @Router /benefits/{id} [get]
func (h *BenefitHandler) GetBenefit(c *gin.Context) {
	id := c.Param("id")
	benefit, err := h.service.GetBenefit(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(c, http.StatusNotFound, "Benefit not found", nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Internal Server Error", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Benefit fetched successfully", benefit)
}

// @Summary Create a new benefit
// @Tags Benefits
// @Security BearerAuth
// @Accept json
// @Param benefit body dto.CreateBenefitRequest true "Benefit data"
// @Success 201 {object} utils.APIResponse{data=model.Benefit}
// @Router /benefits [post]
func (h *BenefitHandler) CreateBenefit(c *gin.Context) {
	var req dto.CreateBenefitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid input", err.Error())
		return
	}

	benefit, err := h.service.CreateBenefit(req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create benefit", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Benefit created successfully", benefit)
}

// @Summary Update a benefit
// @Tags Benefits
// @Security BearerAuth
// @Param id path string true "Benefit ID"
// @Accept json
// @Param benefit body dto.UpdateBenefitRequest true "Update data"
// @Success 200 {object} utils.APIResponse{data=model.Benefit}
// @Router /benefits/{id} [put]
func (h *BenefitHandler) UpdateBenefit(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdateBenefitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid input", err.Error())
		return
	}

	benefit, err := h.service.UpdateBenefit(id, req)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(c, http.StatusNotFound, "Benefit not found", nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Internal Server Error", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Benefit updated successfully", benefit)
}

// @Summary Delete a benefit
// @Tags Benefits
// @Security BearerAuth
// @Param id path string true "Benefit ID"
// @Success 200 {object} utils.APIResponse
// @Router /benefits/{id} [delete]
func (h *BenefitHandler) DeleteBenefit(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.DeleteBenefit(id); err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(c, http.StatusNotFound, "Benefit not found", nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Internal Server Error", err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, "Benefit deleted successfully", nil)
}
