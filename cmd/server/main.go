package main

import (
	"FoodGrid/internal/api"
	"FoodGrid/internal/service"
	"FoodGrid/internal/store"
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	loadConfigurationFile()

	database := connectToDatabase()
	defer database.Close()

	app := createWebApplication(database)
	runServer(app)
}

func loadConfigurationFile() {
	if err := godotenv.Load(".env"); err != nil {
		log.Println("No configuration file found, using system settings")
	}
}

func connectToDatabase() *sql.DB {
	database, err := openDatabaseConnection()
	if err != nil {
		log.Fatalf("Cannot connect to database: %v", err)
	}
	log.Println("✅ Connected to database successfully")
	return database
}

func openDatabaseConnection() (*sql.DB, error) {
	connectionDetails := getDatabaseConnectionDetails()

	database, err := sql.Open("postgres", connectionDetails)
	if err != nil {
		return nil, fmt.Errorf("cannot open database: %w", err)
	}

	if err := database.Ping(); err != nil {
		return nil, fmt.Errorf("cannot reach database: %w", err)
	}

	return database, nil
}

func getDatabaseConnectionDetails() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		getSettingOrDefault("DB_HOST", "localhost"),
		getSettingOrDefault("DB_PORT", "5432"),
		getSettingOrDefault("DB_USER", "postgres"),
		getSettingOrDefault("DB_PASSWORD", ""),
		getSettingOrDefault("DB_NAME", "food_grid"),
		getSettingOrDefault("DB_SSLMODE", "disable"),
	)
}

func createWebApplication(db *sql.DB) *gin.Engine {
	gin.SetMode(getSettingOrDefault("GIN_MODE", gin.DebugMode))

	app := gin.Default()
	app.SetTrustedProxies(nil)

	// Health check
	app.GET("/health", checkServerHealth)

	// Initialize repositories
	userRepo := store.NewUserRepository(db)
	donorRepo := store.NewPostgresDonorStore(db)
	foodRepo := store.NewPostgresFoodItemStore(db)
	pickupRepo := store.NewPostgresPickupStore(db)

	// Initialize services
	authService, err := service.NewAuthServiceFromEnv(userRepo)
	if err != nil {
		log.Printf("Warning: Auth service initialization error: %v", err)
	}
	donorService := service.NewDonorService(donorRepo)
	foodService := service.NewFoodItemService(foodRepo)
	pickupService := service.NewPickupService(pickupRepo)

	// Initialize router with handlers
	router := api.NewRouter(authService, donorService, foodService, pickupService)

	// Mount API routes
	app.Any("/v1/*path", gin.WrapH(router))

	return app
}

func checkServerHealth(c *gin.Context) {
	c.JSON(200, gin.H{
		"status":  "ok",
		"service": "FoodGrid API",
	})
}

func runServer(app *gin.Engine) {
	port := getSettingOrDefault("SERVER_PORT", "8080")
	address := ":" + port

	log.Printf("🚀 Server is running on http://localhost:%s", port)

	if err := app.Run(address); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

func getSettingOrDefault(settingName, defaultValue string) string {
	if value := os.Getenv(settingName); value != "" {
		return value
	}
	return defaultValue
}
