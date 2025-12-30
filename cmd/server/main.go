package main

import (
	"fmt"
	"log"
	"log/slog"
	"os"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/pei223/go-echo-sample/config"
	"github.com/pei223/go-echo-sample/internal/handler"
	customMiddleware "github.com/pei223/go-echo-sample/internal/middleware"
	"github.com/pei223/go-echo-sample/internal/model"
	"github.com/pei223/go-echo-sample/internal/repository"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	logger.Info("starting application")

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load config", slog.String("error", err.Error()))
		log.Fatalf("Failed to load config: %v", err)
	}

	dsn := cfg.GetDSN()
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Info),
	})
	if err != nil {
		logger.Error("failed to connect to database", slog.String("error", err.Error()))
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := db.AutoMigrate(&model.User{}); err != nil {
		logger.Error("failed to migrate database", slog.String("error", err.Error()))
		log.Fatalf("Failed to migrate database: %v", err)
	}

	logger.Info("database migration completed")

	userRepo := repository.NewUserRepository(db)

	userHandler := handler.NewUserHandler(userRepo, db)

	e := echo.New()

	// echo settings
	e.HTTPErrorHandler = customMiddleware.CustomErrorHandler
	e.Validator = handler.NewValidator()

	// common middlewares
	e.Use(customMiddleware.RequestID())
	e.Use(customMiddleware.StructuredLogger(logger))
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{echo.GET, echo.POST, echo.PUT, echo.DELETE},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept},
	}))

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{
			"status": "ok",
		})
	})

	// routings
	usersGroup := e.Group("/users")
	{
		usersGroup.POST("", userHandler.CreateUser)
		usersGroup.GET("", userHandler.GetUsers)
		userGroup := usersGroup.Group("/:id", customMiddleware.UserID())
		{
			userGroup.GET("", userHandler.GetUser)
			userGroup.PUT("", userHandler.UpdateUser)
			userGroup.DELETE("", userHandler.DeleteUser)
			userGroup.POST("/avatar", userHandler.UploadAvatar)
			userGroup.GET("/avatar", userHandler.GetAvatar)
		}
	}

	address := fmt.Sprintf(":%s", cfg.ServerPort)
	logger.Info("starting server", slog.String("address", address))
	if err := e.Start(address); err != nil {
		logger.Error("failed to start server", slog.String("error", err.Error()))
		log.Fatalf("Failed to start server: %v", err)
	}
}
