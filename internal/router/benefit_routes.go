package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jordisetiawan/insurance-product-service/internal/handler"
	"github.com/jordisetiawan/insurance-product-service/internal/middleware"
)

func SetupBenefitRoutes(r *gin.Engine, benefitHandler *handler.BenefitHandler, secret string) {
	api := r.Group("/api/v1")
	{
		benefits := api.Group("/benefits")
		{
			// Publicly accessible GET endpoints (or protected by AuthMiddleware only)
			benefits.GET("", benefitHandler.GetBenefits)
			benefits.GET("/:id", benefitHandler.GetBenefit)

			// Admin-only endpoints with specific permissions
			benefits.POST("", // Create Benefit
				middleware.AuthMiddleware(secret),
				middleware.RoleMiddleware("ADMIN"),
				middleware.PermissionMiddleware("manage_products"),
				benefitHandler.CreateBenefit,
			)
			benefits.PUT("/:id", // Update Benefit
				middleware.AuthMiddleware(secret),
				middleware.RoleMiddleware("ADMIN"),
				middleware.PermissionMiddleware("manage_products"),
				benefitHandler.UpdateBenefit,
			)
			benefits.DELETE("/:id", // Delete Benefit
				middleware.AuthMiddleware(secret),
				middleware.RoleMiddleware("ADMIN"),
				middleware.PermissionMiddleware("manage_products"),
				benefitHandler.DeleteBenefit,
			)
		}
	}
}
