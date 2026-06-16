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

type PlanBenefitHandler struct {
	service service.PlanBenefitService
}

func NewPlanBenefitHandler(
	service service.PlanBenefitService,
) *PlanBenefitHandler {
	return &PlanBenefitHandler{
		service: service,
	}
}

// @Summary Get all plan benefits
// @Tags PlanBenefits
// @Security BearerAuth
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Param search query string false "Search by notes"
// @Success 200 {object} utils.APIResponse{data=map[string]interface{}}
// @Router /plan-benefits [get]
func (h *PlanBenefitHandler) GetPlanBenefits(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	search := c.Query("search")

	planBenefits, total, err := h.service.GetPlanBenefits(page, limit, search)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch plan benefits", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Plan benefits fetched successfully", gin.H{
		"plan_benefits": planBenefits,
		"meta": gin.H{
			"total": total,
			"page":  page,
			"limit": limit,
		},
	})
}

// @Summary Get a single plan benefit
// @Tags PlanBenefits
// @Security BearerAuth
// @Param id path string true "Plan Benefit ID"
// @Success 200 {object} utils.APIResponse{data=model.PlanBenefit}
// @Router /plan-benefits/{id} [get]
func (h *PlanBenefitHandler) GetPlanBenefit(c *gin.Context) {
	id := c.Param("id")
	planBenefit, err := h.service.GetPlanBenefit(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(c, http.StatusNotFound, "Plan benefit not found", nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Internal Server Error", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Plan benefit fetched successfully", planBenefit)
}

// @Summary Create a new plan benefit
// @Tags PlanBenefits
// @Security BearerAuth
// @Accept json
// @Param plan_benefit body dto.CreatePlanBenefitRequest true "Plan benefit data"
// @Success 201 {object} utils.APIResponse{data=model.PlanBenefit}
// @Router /plan-benefits [post]
func (h *PlanBenefitHandler) CreatePlanBenefit(c *gin.Context) {
	var req dto.CreatePlanBenefitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid input", err.Error())
		return
	}

	planBenefit, err := h.service.CreatePlanBenefit(req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create plan benefit", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Plan benefit created successfully", planBenefit)
}

// @Summary Update a plan benefit
// @Tags PlanBenefits
// @Security BearerAuth
// @Param id path string true "Plan Benefit ID"
// @Accept json
// @Param plan_benefit body dto.UpdatePlanBenefitRequest true "Update data"
// @Success 200 {object} utils.APIResponse{data=model.PlanBenefit}
// @Router /plan-benefits/{id} [put]
func (h *PlanBenefitHandler) UpdatePlanBenefit(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdatePlanBenefitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid input", err.Error())
		return
	}

	planBenefit, err := h.service.UpdatePlanBenefit(id, req)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(c, http.StatusNotFound, "Plan benefit not found", nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Internal Server Error", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Plan benefit updated successfully", planBenefit)
}

// @Summary Delete a plan benefit
// @Tags PlanBenefits
// @Security BearerAuth
// @Param id path string true "Plan Benefit ID"
// @Success 200 {object} utils.APIResponse
// @Router /plan-benefits/{id} [delete]
func (h *PlanBenefitHandler) DeletePlanBenefit(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.DeletePlanBenefit(id); err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(c, http.StatusNotFound, "Plan benefit not found", nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Internal Server Error", err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, "Plan benefit deleted successfully", nil)
}
