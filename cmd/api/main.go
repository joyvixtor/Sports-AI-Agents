package api

import (
	"log/slog"
	"os"

	"github.com/joho/godotenv"
	"github.com/joyvixtor/sports-ai-agents/internal/config"
)

func main() {
	if err := godotenv.Load(); err != nil {
		slog.Warn("warn, .env not found")
	}

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}
}
