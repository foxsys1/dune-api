package main

import (
	"dune-api/handlers"
	"dune-api/middleware"
	"dune-api/models"
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	_ = godotenv.Load()
	dsn := os.Getenv("DSN")
	if dsn == "" {
		log.Fatal("there are no DSN to load")
	}
	port := os.Getenv("PORT") 
	if port == "" {
		port = "8080"
	}
	jwtSecret := os.Getenv("JWT_SECRET") 
	if jwtSecret == "" {
		log.Fatal("there is no jwt secret key")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to load database")
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("failed to load sqlDB")
	}
	sqlDB.SetConnMaxIdleTime(time.Minute * 5)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(25)
	if err := db.AutoMigrate(&models.Agent{}, &models.SpiceLog{}); err != nil {
		log.Fatal("failed to migrate DB")
	}
	a := handlers.NewAuthHandler(db, []byte(jwtSecret))
	r := gin.Default()
	r.POST("/agents/register", a.RegisterAgent)
	r.POST("/agents/login", a.LoginAgent)
	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware([]byte(jwtSecret)))
	protected.POST("/spice", a.StoreSpice)
	protected.GET("/agents/me", a.GetAgent)
	protected.GET("/spice", a.GetSpice)
	protected.DELETE("/spice/:id", a.DeleteSpice)
	r.Run(":" + port)
}