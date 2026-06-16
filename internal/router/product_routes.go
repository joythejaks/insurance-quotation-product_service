package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jordisetiawan/insurance-product-service/internal/handler"
	"github.com/jordisetiawan/insurance-product-service/internal/middleware"
)

func SetupProductRoutes(r *gin.Engine, productHandler *handler.ProductHandler, secret string) {
	api := r.Group("/api/v1")
	{
		products := api.Group("/products")
		{
			// Publicly accessible GET endpoints (or protected by AuthMiddleware only)
			products.GET("", productHandler.GetProducts)
			products.GET("/:id", productHandler.GetProduct)

			// Admin-only endpoints with specific permissions
			products.POST("", // Create Product
				middleware.AuthMiddleware(secret),
				middleware.RoleMiddleware("ADMIN"),
				middleware.PermissionMiddleware("manage_products"), // Contoh permission
				productHandler.CreateProduct,
			)
			products.PUT("/:id", // Update Product
				middleware.AuthMiddleware(secret),
				middleware.RoleMiddleware("ADMIN"),
				middleware.PermissionMiddleware("manage_products"), // Contoh permission
				productHandler.UpdateProduct,
			)
			products.DELETE("/:id", // Delete Product
				middleware.AuthMiddleware(secret),
				middleware.RoleMiddleware("ADMIN"),
				middleware.PermissionMiddleware("manage_products"), // Contoh permission
				productHandler.DeleteProduct,
			)
		}
	}
}
