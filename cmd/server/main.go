// @title           mongo-repl-admin API
// @version         1.0
// @description     MongoDB Replica Set Admin & Monitoring API
// @host            localhost:8080
// @BasePath        /api/v1
// @schemes         http https

package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"
	"go.uber.org/zap"

	"github.com/duydinhle/mongo-repl-admin/api/dto"
	"github.com/duydinhle/mongo-repl-admin/api/handler"
	"github.com/duydinhle/mongo-repl-admin/internal/analyzer"
	"github.com/duydinhle/mongo-repl-admin/internal/collector"
	"github.com/duydinhle/mongo-repl-admin/internal/config"
	_ "github.com/duydinhle/mongo-repl-admin/swagger"
)

func main() {
	logger, _ := zap.NewProduction()
	defer logger.Sync() //nolint:errcheck

	cfg := config.Load()

	if len(cfg.MongoDB.Clusters) == 0 {
		logger.Fatal("no MongoDB clusters configured")
	}
	clusterCfg := cfg.MongoDB.Clusters[0]

	coll, err := collector.New(clusterCfg, logger)
	if err != nil {
		logger.Fatal("failed to create collector", zap.Error(err))
	}

	anlyz := analyzer.New(cfg.Thresholds, logger)

	clusterH := handler.NewClusterHandler(coll, anlyz)
	nodeH := handler.NewNodeHandler(coll, anlyz)
	analysisH := handler.NewAnalysisHandler(coll, anlyz)

	e := echo.New()
	e.HideBanner = true
	e.HidePort = true

	e.Use(middleware.RequestID())
	e.Use(middleware.Recover())
	e.Use(middleware.LoggerWithConfig(middleware.LoggerConfig{
		Format: `{"time":"${time_rfc3339}","id":"${id}","method":"${method}","uri":"${uri}","status":${status},"latency_ms":${latency}}` + "\n",
	}))

	// Swagger UI — populated after running `make swagger`
	e.GET("/swagger/*", echoSwagger.WrapHandler)

	// Health check
	e.GET("/health", healthHandler)

	v1 := e.Group("/api/v1")
	handler.RegisterClusterRoutes(v1, clusterH)
	handler.RegisterNodeRoutes(v1, nodeH)
	handler.RegisterAnalysisRoutes(v1, analysisH)

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	logger.Info("starting server", zap.String("addr", addr), zap.String("env", cfg.Server.Env))

	go func() {
		if err := e.Start(addr); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := coll.Close(ctx); err != nil {
		logger.Warn("collector close error", zap.Error(err))
	}
	if err := e.Shutdown(ctx); err != nil {
		logger.Error("shutdown error", zap.Error(err))
		os.Exit(1)
	}
	logger.Info("server stopped")
}

// healthHandler godoc
// @Summary      Health check
// @Description  Returns server liveness status.
// @Tags         system
// @Produce      json
// @Success      200  {object}  dto.APIResponse
// @Router       /health [get]
func healthHandler(c echo.Context) error {
	return dto.OK(c, map[string]string{"status": "ok"})
}
