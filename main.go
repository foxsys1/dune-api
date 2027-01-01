package main

import (
	"context"
	"dune-api/handlers"
	"dune-api/middleware"
	"dune-api/models"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func setupRouter(db *gorm.DB, jwtSecret []byte) *gin.Engine {
	a := handlers.NewAuthHandler(db, []byte(jwtSecret))
	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{"http://localhost:5173"},
		AllowMethods: []string{"GET", "POST", "DELETE", "PUT", "OPTIONS"},
		AllowHeaders: []string{"Authorization", "Origin", "Content-Type"},
	}))
	r.POST("/agents/register", a.RegisterAgent)
	r.POST("/agents/login", a.LoginAgent)
	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware([]byte(jwtSecret)))
	protected.POST("/spice", a.StoreSpice)
	protected.GET("/agents/me", a.GetAgent)
	protected.GET("/spice", a.GetSpice)
	protected.DELETE("/spice/:id", a.DeleteSpice)
	return r
}

func main() {
	_ = godotenv.Load()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	dsn := os.Getenv("DSN")
	if dsn == "" {
		slog.Error("DATABASE_URL is not set")
		os.Exit(1)
	}
	port := os.Getenv("PORT") 
	if port == "" {
		port = "8080"
	}
	jwtSecret := os.Getenv("JWT_SECRET") 
	if jwtSecret == "" {
		slog.Error("JWT_SECRET is not set")
		os.Exit(1)
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		slog.Error("failed to connect to database", "err", err)
		os.Exit(1)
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
	r := setupRouter(db, []byte(jwtSecret))
	slog.Info("database connected to the server")
	slog.Info("server starting", "port", port)
	srv := &http.Server{
		Addr: ":" + port,
		Handler: r,
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		slog.Info("server starting", "port", port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server crashed", "err", err)
			os.Exit(1)
		}
		}()
		<-ctx.Done()
		slog.Info("shutdown signal received, draining active requests...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5 * time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			slog.Error("forced shutdown", "err", err)
		}
		if err := sqlDB.Close(); err != nil {
			slog.Error("failed to close database", "err", err)
		}
		slog.Info("server stopped cleanly")
	
}