package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/jordisetiawan/insurance-product-service/docs"
	"github.com/jordisetiawan/insurance-product-service/internal/config"
	"github.com/jordisetiawan/insurance-product-service/internal/database"
	"github.com/jordisetiawan/insurance-product-service/internal/handler"
	"github.com/jordisetiawan/insurance-product-service/internal/middleware"
	"github.com/jordisetiawan/insurance-product-service/internal/model"
	"github.com/jordisetiawan/insurance-product-service/internal/repository"
	"github.com/jordisetiawan/insurance-product-service/internal/router"
	"github.com/jordisetiawan/insurance-product-service/internal/service"
	"github.com/jordisetiawan/insurance-product-service/internal/utils"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
)

// @title Insurance Quotation Product Service API
// @version 1.0
// @description API documentation for managing insurance products and quotations.
// @host localhost:8082
// @BasePath /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using default configurations")
	}

	cfg := config.LoadConfig()
	utils.InitLogger()

	db, err := database.NewPostgres(cfg)
	if err != nil {
		utils.Log.Fatal("Failed to connect to database", zap.Error(err))
	}

	// Ensure table exists
	if err := db.AutoMigrate(&model.Product{}, &model.Benefit{}, &model.Plan{}, &model.PlanBenefit{}); err != nil {
		utils.Log.Fatal("Failed to migrate database", zap.Error(err))
	}

	productRepo := repository.NewProductRepository(db)
	productService := service.NewProductService(productRepo)
	productHandler := handler.NewProductHandler(productService)

	benefitRepo := repository.NewBenefitRepository(db)
	benefitService := service.NewBenefitService(benefitRepo)
	benefitHandler := handler.NewBenefitHandler(benefitService)

	planRepo := repository.NewPlanRepository(db)
	planService := service.NewPlanService(planRepo)
	planHandler := handler.NewPlanHandler(planService)

	planBenefitRepo := repository.NewPlanBenefitRepository(db)
	planBenefitService := service.NewPlanBenefitService(planBenefitRepo)
	planBenefitHandler := handler.NewPlanBenefitHandler(planBenefitService)

	r := gin.Default()
	r.Use(middleware.ErrorHandler())
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	router.SetupProductRoutes(r, productHandler, cfg.JWTSecret)
	router.SetupBenefitRoutes(r, benefitHandler, cfg.JWTSecret)
	router.SetupPlanRoutes(r, planHandler, cfg.JWTSecret)
	router.SetupPlanBenefitRoutes(r, planBenefitHandler, cfg.JWTSecret)
	server := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.AppPort),
		Handler: r,
	}
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			utils.Log.Fatal("Failed to start server", zap.Error(err))
		}
	}()
	utils.Log.Info("Server started", zap.String("port", cfg.AppPort))

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	utils.Log.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		utils.Log.Fatal("Server forced to shutdown", zap.Error(err))
	}

	utils.Log.Info("Server exiting")
}
