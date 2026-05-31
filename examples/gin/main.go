package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/alanfranciscos/lgtm-observability-sdk-go/pkg/telemetry"
	"github.com/alanfranciscos/lgtm-observability-sdk-go/pkg/telemetry/middleware"
	"github.com/gin-gonic/gin"
	otellog "go.opentelemetry.io/otel/log"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Initialize SDK
	if err := telemetry.Init(ctx); err != nil {
		log.Fatalf("failed to initialize telemetry: %v", err)
	}

	r := gin.New()
	serviceName := os.Getenv("OTEL_SERVICE_NAME")
	if serviceName == "" {
		serviceName = "example-gin-service"
	}

	// Use our middleware
	r.Use(middleware.GinMiddleware(serviceName))
	r.Use(gin.Recovery())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.GET("/error", func(c *gin.Context) {
		c.Error(errors.New("something went wrong in the business logic"))
		telemetry.Info(c.Request.Context(), "depois do erro")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	})

	r.GET("/sensitive", func(c *gin.Context) {
		// Example of sensitive data in query params that will be redacted
		// And custom attributes that will be merged into the JSON log
		telemetry.Info(c.Request.Context(), "demonstrando atributos customizados",
			otellog.String("user_id", "user_123"),
			otellog.Int("account_id", 999),
		)
		c.JSON(http.StatusOK, gin.H{"message": "check your logs for redacted fields and user_id"})
	})

	srv := &http.Server{
		Addr:    ":8081",
		Handler: r,
	}

	go func() {
		log.Printf("Starting server on :8081")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	// Shutdown SDK
	if err := telemetry.Shutdown(shutdownCtx); err != nil {
		log.Fatal("Telemetry shutdown error:", err)
	}

	log.Println("Server exiting")
}
