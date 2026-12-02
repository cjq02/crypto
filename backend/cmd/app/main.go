package main

import (
	"log"
	"os"
	"strings"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/joho/godotenv"

	"crypto-api/internal/app"
	"crypto-api/internal/config"
	"crypto-api/internal/logger"
	"crypto-api/internal/model"
	"crypto-api/internal/service"
)

func main() {
	_ = godotenv.Load(".env")
	_ = godotenv.Load(".env.local")

	dbCfg := config.NewDatabaseConfig()
	db, err := config.NewDatabase(dbCfg)
	if err != nil {
		log.Fatal("database: ", err)
	}
	defer db.Close()

	sqlDB, err := db.DB.DB()
	if err != nil {
		log.Fatal("get sql.DB: ", err)
	}
	if err := sqlDB.Ping(); err != nil {
		log.Fatal("database ping: ", err)
	}

	if shouldAutoMigrate() {
		if err := db.AutoMigrate(
			&model.User{},
			&model.CryptoAsset{},
			&model.CryptoPriceAlert{},
			&model.CryptoPriceAlertLog{},
			&model.ChatMessage{},
			&model.AIModelConfig{},
			&model.SystemConfig{},
		); err != nil {
			log.Fatal("migrate: ", err)
		}
		log.Println("database automigrate enabled")
	} else {
		log.Println("database automigrate skipped")
	}

	logDir := os.Getenv("LOG_DIR")
	if logDir == "" {
		logDir = "./logs"
	}
	appLogger, err := logger.NewLogger(logDir)
	if err != nil {
		log.Fatal("logger: ", err)
	}
	defer appLogger.Close()

	authService := service.NewAuthService(db.DB)
	if err := authService.EnsureSingleUser(os.Getenv("ADMIN_USERNAME"), os.Getenv("ADMIN_PASSWORD")); err != nil {
		log.Println("seed user:", err)
	}

	secretKey := os.Getenv("JWT_SECRET_KEY")
	if secretKey == "" {
		secretKey = "crypto-secret-key-change-in-production"
	}
	jwtService := service.NewJWTService(secretKey)

	aiConfig := config.NewAIConfig()
	var aiClient *service.AIClient
	if aiConfig.Enabled() {
		aiClient = service.NewAIClient(aiConfig)
	}
	aiModelService := service.NewAIModelService(db.DB)
	aiModelService.SeedFromEnv(aiConfig.BaseURL, aiConfig.APIKey, aiConfig.Model)

	feishuConfig := config.NewFeishuConfig()
	feishuService := service.NewFeishuService(feishuConfig)
	systemConfigService := service.NewSystemConfigService(db.DB)
	if err := systemConfigService.EnsureDefaults(); err != nil {
		log.Println("seed system configs:", err)
	}
	marketPriceService := service.NewMarketPriceService()

	var rdb *redis.Client
	if redisAddr := strings.TrimSpace(os.Getenv("REDIS_ADDR")); redisAddr != "" {
		rdb = redis.NewClient(&redis.Options{
			Addr:     redisAddr,
			Password: os.Getenv("REDIS_PASSWORD"),
			DB:       0,
		})
		marketPriceService.SetRedisClient(rdb)
	}

	snapshotStore := service.NewPriceSnapshotStore(60*24, rdb)
	cryptoAlertService := service.NewCryptoAlertService(db.DB, marketPriceService, feishuService, appLogger, snapshotStore, systemConfigService, aiClient, aiModelService)
	cryptoAlertService.StartPolling(10 * time.Second)

	engine := app.SetupRouter(authService, jwtService, cryptoAlertService, aiModelService, systemConfigService, appLogger)

	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":3502"
	}
	log.Println("listen", addr, "- crypto backend v1.0.0")
	if err := engine.Run(addr); err != nil {
		log.Fatal(err)
	}
}

func shouldAutoMigrate() bool {
	if value, ok := os.LookupEnv("AUTO_MIGRATE"); ok {
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "1", "true", "yes", "on":
			return true
		case "0", "false", "no", "off":
			return false
		default:
			log.Printf("invalid AUTO_MIGRATE value %q, fallback to APP_ENV", value)
		}
	}
	return os.Getenv("APP_ENV") == "development"
}
