package routes

import (
	"auth/internal/config"
	"auth/internal/controllers"
	"auth/internal/middleware"
	"auth/internal/repository/mongodb"
	"auth/internal/services"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func SetupRoutes(r *gin.Engine, db *mongo.Database, cfg *config.Config) {
	// Initialize repositories
	userRepo := mongodb.NewUserRepository(db)
	otpRepo := mongodb.NewOTPRepository(db)

	// Initialize services
	jwtService := services.NewJWTService(cfg.JWT.Secret)
	emailService := services.NewEmailService(cfg.Email)
	authService := services.NewAuthService(userRepo, otpRepo, jwtService, emailService)

	// Initialize controllers
	authController := controllers.NewAuthController(authService)
	userController := controllers.NewUserController()
	adminController := controllers.NewAdminController(userRepo)

	// Auth routes
	auth := r.Group("/auth")
	{
		auth.POST("/send-otp", authController.SendOTP)
		auth.POST("/verify-otp", authController.VerifyOTP)
	}

	// Public API routes
	api := r.Group("/api")
	{
		api.GET("/public", userController.PublicRoute)
		api.GET("/profile", middleware.AuthMiddleware(jwtService), userController.GetProfile)
	}

	// Admin routes
	admin := r.Group("/admin")
	admin.Use(middleware.AuthMiddleware(jwtService))
	admin.Use(middleware.AdminMiddleware())
	{
		admin.GET("/users", adminController.GetUsers)
	}
}
