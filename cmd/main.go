package main

import (
	"fmt"
	"log"
	"log/slog"
	"os"

	"github.com/barretot/go-transactions-validate/internal/api"
	"github.com/gin-gonic/gin"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	slog.Info("starting application", "service", "go-transactions-validate")

	r := gin.Default()

	api.RegisterRoutes(r)
	slog.Info("routes registered successfully")

	port := ":8080"
	slog.Info("starting HTTP server", "port", port)
	fmt.Println("Server running on", port)
	if err := r.Run(port); err != nil {
		slog.Error("failed to start server", "error", err, "port", port)
		log.Fatal("Failed to start server:", err)
	}
}
