package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jordisetiawan/insurance-product-service/internal/handler"
	"github.com/jordisetiawan/insurance-product-service/internal/middleware"
)

func SetupPlanRoutes(r *gin.Engine, planHandler *handler.PlanHandler, secret string) {
	api := r.Group("/api/v1")
	{
		plans := api.Group("/plans")
		{
			plans.GET("", planHandler.GetPlans)
			plans.GET("/:id", planHandler.GetPlan)

			plans.POST("",
				middleware.AuthMiddleware(secret),
				middleware.RoleMiddleware("ADMIN"),
				middleware.PermissionMiddleware("manage_products"),
				planHandler.CreatePlan,
			)
			plans.PUT("/:id",
				middleware.AuthMiddleware(secret),
				middleware.RoleMiddleware("ADMIN"),
				middleware.PermissionMiddleware("manage_products"),
				planHandler.UpdatePlan,
			)
			plans.DELETE("/:id",
				middleware.AuthMiddleware(secret),
				middleware.RoleMiddleware("ADMIN"),
				middleware.PermissionMiddleware("manage_products"),
				planHandler.DeletePlan,
			)
		}
	}
}
