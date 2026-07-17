package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jordisetiawan/insurance-product-service/internal/handler"
	"github.com/jordisetiawan/insurance-product-service/internal/middleware"
)

func SetupPlanBenefitRoutes(r *gin.Engine, planBenefitHandler *handler.PlanBenefitHandler, secret string) {
	api := r.Group("/api/v1")
	{
		planBenefits := api.Group("/plan-benefits")
		{
			planBenefits.GET("", planBenefitHandler.GetPlanBenefits)
			planBenefits.GET("/:id", planBenefitHandler.GetPlanBenefit)

			planBenefits.POST("",
				middleware.AuthMiddleware(secret),
				middleware.RoleMiddleware("ADMIN"),
				middleware.PermissionMiddleware("manage_products"),
				planBenefitHandler.CreatePlanBenefit,
			)
			planBenefits.PUT("/:id",
				middleware.AuthMiddleware(secret),
				middleware.RoleMiddleware("ADMIN"),
				middleware.PermissionMiddleware("manage_products"),
				planBenefitHandler.UpdatePlanBenefit,
			)
			planBenefits.DELETE("/:id",
				middleware.AuthMiddleware(secret),
				middleware.RoleMiddleware("ADMIN"),
				middleware.PermissionMiddleware("manage_products"),
				planBenefitHandler.DeletePlanBenefit,
			)
		}
	}
}
