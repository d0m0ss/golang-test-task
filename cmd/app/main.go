package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"task/internal/config"
	repoNum "task/internal/infra/repository/numbers"
	handsNum "task/internal/interfaces/numbers"
	ucNum "task/internal/usecases/numbers"
)

func NewRouter(mainSettings map[string]string, logger *slog.Logger) *gin.Engine {
	if mainSettings["DEBUG"] == "True" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	corsCfg := cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://localhost:3001"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "user_id"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}

	router.Use(cors.New(corsCfg))

	numbersRepo := repoNum.New()
	numbersUC := ucNum.New(numbersRepo)
	numbersHand := handsNum.New(numbersUC, logger)

	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
	router.POST("/numbers", numbersHand.AddNumberHandler)

	return router
}

func main() {
	ac := &config.AppConfig{}
	mainSettings := ac.GetMainSettings()

	host := mainSettings["SERVER_HOST"]
	port := mainSettings["SERVER_PORT"]
	debug := mainSettings["DEBUG"]

	// Инициализация slog
	var handler slog.Handler
	if debug == "True" {
		handler = slog.NewTextHandler(os.Stdout, nil)
	} else {
		handler = slog.NewJSONHandler(os.Stdout, nil)
	}
	logger := slog.New(handler)

	router := NewRouter(mainSettings, logger)

	address := fmt.Sprintf("%s:%s", host, port)
	srv := &http.Server{
		Addr:    address,
		Handler: router,
	}

	// run server
	go func() {
		logger.Info("Starting server", "address", address, "debug", debug)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("listen failed", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutdown signal received")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", "error", err)
		os.Exit(1)
	}
	logger.Info("Server exiting")
}
