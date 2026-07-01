package router

import (
	"github.com/mirza-simsek/net-scope/backend/api/handlers"
	"github.com/mirza-simsek/net-scope/backend/common/service"
	"github.com/mirza-simsek/net-scope/backend/pkg/app"
)

type APIRouter struct{}

func NewAPIRouter() *APIRouter {
	return &APIRouter{}
}

func (APIRouter) RegisterRoutes(a *app.App) {
	api := a.FiberApp.Group("/api")

	healthHandler := handlers.NewHealthHandler()
	portService := service.NewPortCheckService(a.Cfg.Server.PortCheckTimeout)
	portHandler := handlers.NewPortHandler(portService)

	api.Get("/health", healthHandler.Health)
	api.Post("/ports/check", portHandler.Check)
}
