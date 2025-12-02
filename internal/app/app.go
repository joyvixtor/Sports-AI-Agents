package app

import (
	"fmt"

	"github.com/joyvixtor/sports-ai-agents/internal/config"
	"github.com/labstack/echo/v4"
)

type App struct {
	server *echo.Echo
	config *config.Config
}

func New(cfg *config.Config) (*App, error) {
	e := echo.New()

	addr := fmt.Sprintf("0.0.0.0:%s", cfg.Port)

	return &App{
		server: e,
		config: cfg,
	}, nil
}

func (a *App) Run() error {

}

func (a *App) Shutdown() error {

}

func (a *App) InitDependencies() error {

	return nil
}
