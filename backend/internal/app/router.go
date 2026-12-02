package app

import (
	"os"

	"github.com/gin-gonic/gin"

	"crypto-api/internal/handler"
	"crypto-api/internal/logger"
	"crypto-api/internal/middleware"
	"crypto-api/internal/service"
)

func SetupRouter(
	authService *service.AuthService,
	jwtService *service.JWTService,
	cryptoAlertService *service.CryptoAlertService,
	aiModelService *service.AIModelService,
	systemConfigService *service.SystemConfigService,
	appLogger *logger.Logger,
) *gin.Engine {
	r := gin.New()
	r.SetTrustedProxies(nil)
	r.Use(gin.Recovery())
	r.Use(middleware.CORSMiddleware())

	secretKey := os.Getenv("JWT_SECRET_KEY")
	if secretKey == "" {
		secretKey = "crypto-secret-key-change-in-production"
	}
	authMiddleware := middleware.NewAuthMiddleware(secretKey, jwtService.GenerateToken)

	authHandler := handler.NewAuthHandler(authService, jwtService, appLogger)
	cryptoAlertHandler := handler.NewCryptoAlertHandler(cryptoAlertService, appLogger)
	aiModelHandler := handler.NewAIModelHandler(aiModelService, appLogger)
	systemConfigHandler := handler.NewSystemConfigHandler(systemConfigService, appLogger)

	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })

	api := r.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/login", authHandler.Login)
			auth.POST("/logout", authMiddleware.JWTAuth(), authHandler.Logout)
			auth.GET("/me", authMiddleware.JWTAuth(), authHandler.GetProfile)
			auth.POST("/change-password", authMiddleware.JWTAuth(), authHandler.ChangePassword)
		}

		cryptoAlerts := api.Group("/crypto-alerts")
		cryptoAlerts.Use(authMiddleware.JWTAuth())
		{
			cryptoAlerts.GET("", cryptoAlertHandler.List)
			cryptoAlerts.GET("/grouped", cryptoAlertHandler.GroupedList)
			cryptoAlerts.POST("", cryptoAlertHandler.Create)
			cryptoAlerts.GET("/:id", cryptoAlertHandler.GetByID)
			cryptoAlerts.PUT("/:id", cryptoAlertHandler.Update)
			cryptoAlerts.PUT("/:id/enabled", cryptoAlertHandler.UpdateEnabled)
			cryptoAlerts.PUT("/:id/start-from", cryptoAlertHandler.ResetStartFrom)
			cryptoAlerts.DELETE("/:id", cryptoAlertHandler.Delete)
			cryptoAlerts.GET("/:id/logs", cryptoAlertHandler.ListLogs)
			cryptoAlerts.POST("/:id/test-notify", cryptoAlertHandler.TestNotify)
			cryptoAlerts.POST("/assets", cryptoAlertHandler.CreateAsset)
			cryptoAlerts.GET("/assets", cryptoAlertHandler.ListAssets)
			cryptoAlerts.POST("/assets/reorder", cryptoAlertHandler.ReorderAssets)
			cryptoAlerts.PUT("/assets/:id", cryptoAlertHandler.UpdateAsset)
			cryptoAlerts.DELETE("/assets/:id", cryptoAlertHandler.DeleteAsset)
			cryptoAlerts.POST("/assets/:id/copy", cryptoAlertHandler.CopyAsset)
			cryptoAlerts.PUT("/assets/notify-all", cryptoAlertHandler.NotifyAllAssets)
			cryptoAlerts.GET("/price-history", cryptoAlertHandler.GetPriceHistory)
			cryptoAlerts.GET("/klines", cryptoAlertHandler.GetKlines)
			cryptoAlerts.POST("/klines/analyze", cryptoAlertHandler.AnalyzeKlines)
			cryptoAlerts.GET("/klines/analyses", cryptoAlertHandler.ListKlineAnalyses)
		}

		aiModels := api.Group("/ai-models")
		aiModels.Use(authMiddleware.JWTAuth())
		{
			aiModels.GET("", aiModelHandler.List)
			aiModels.POST("", aiModelHandler.Create)
			aiModels.PUT("/:id", aiModelHandler.Update)
			aiModels.DELETE("/:id", aiModelHandler.Delete)
			aiModels.POST("/:id/select", aiModelHandler.Select)
			aiModels.POST("/:id/test", aiModelHandler.Test)
			aiModels.POST("/:id/duplicate", aiModelHandler.Duplicate)
		}

		systemConfigs := api.Group("/system-configs")
		systemConfigs.Use(authMiddleware.JWTAuth())
		{
			systemConfigs.GET("", systemConfigHandler.List)
			systemConfigs.GET("/:key", systemConfigHandler.Get)
			systemConfigs.PUT("/:key", systemConfigHandler.Update)
		}
	}

	return r
}
