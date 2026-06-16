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

type PlanHandler struct {
	service service.PlanService
}

func NewPlanHandler(
	service service.PlanService,
) *PlanHandler {
	return &PlanHandler{
		service: service,
	}
}

// @Summary Get all plans
// @Tags Plans
// @Security BearerAuth
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Param search query string false "Search by name or code"
// @Success 200 {object} utils.APIResponse{data=map[string]interface{}}
// @Router /plans [get]
func (h *PlanHandler) GetPlans(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	search := c.Query("search")

	plans, total, err := h.service.GetPlans(page, limit, search)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch plans", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Plans fetched successfully", gin.H{
		"plans": plans,
		"meta": gin.H{
			"total": total,
			"page":  page,
			"limit": limit,
		},
	})
}

// @Summary Get a single plan
// @Tags Plans
// @Security BearerAuth
// @Param id path string true "Plan ID"
// @Success 200 {object} utils.APIResponse{data=model.Plan}
// @Router /plans/{id} [get]
func (h *PlanHandler) GetPlan(c *gin.Context) {
	id := c.Param("id")
	plan, err := h.service.GetPlan(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(c, http.StatusNotFound, "Plan not found", nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Internal Server Error", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Plan fetched successfully", plan)
}

// @Summary Create a new plan
// @Tags Plans
// @Security BearerAuth
// @Accept json
// @Param plan body dto.CreatePlanRequest true "Plan data"
// @Success 201 {object} utils.APIResponse{data=model.Plan}
// @Router /plans [post]
func (h *PlanHandler) CreatePlan(c *gin.Context) {
	var req dto.CreatePlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid input", err.Error())
		return
	}

	plan, err := h.service.CreatePlan(req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create plan", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Plan created successfully", plan)
}

// @Summary Update a plan
// @Tags Plans
// @Security BearerAuth
// @Param id path string true "Plan ID"
// @Accept json
// @Param plan body dto.UpdatePlanRequest true "Update data"
// @Success 200 {object} utils.APIResponse{data=model.Plan}
// @Router /plans/{id} [put]
func (h *PlanHandler) UpdatePlan(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdatePlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid input", err.Error())
		return
	}

	plan, err := h.service.UpdatePlan(id, req)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(c, http.StatusNotFound, "Plan not found", nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Internal Server Error", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Plan updated successfully", plan)
}

// @Summary Delete a plan
// @Tags Plans
// @Security BearerAuth
// @Param id path string true "Plan ID"
// @Success 200 {object} utils.APIResponse
// @Router /plans/{id} [delete]
func (h *PlanHandler) DeletePlan(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.DeletePlan(id); err != nil {
		if err == gorm.ErrRecordNotFound {
			utils.ErrorResponse(c, http.StatusNotFound, "Plan not found", nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Internal Server Error", err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, "Plan deleted successfully", nil)
}
