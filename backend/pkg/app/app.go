package app

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/mirza-simsek/net-scope/backend/pkg/config"
)

type Router interface {
	RegisterRoutes(a *App)
}

type App struct {
	FiberApp *fiber.App
	Cfg      config.Config
}

func New(r Router, cfg config.Config) *App {
	fiberApp := fiber.New(fiber.Config{
		AppName:      "NetScope API",
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if fiberErr, ok := err.(*fiber.Error); ok {
				code = fiberErr.Code
			}

			return c.Status(code).JSON(fiber.Map{
				"success": false,
				"message": err.Error(),
			})
		},
	})

	a := &App{
		FiberApp: fiberApp,
		Cfg:      cfg,
	}

	fiberApp.Use(recover.New())
	fiberApp.Use(logger.New())
	fiberApp.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept",
	}))

	r.RegisterRoutes(a)

	return a
}

func (a *App) Start() error {
	return a.FiberApp.Listen(fmt.Sprintf("%s:%s", a.Cfg.Server.Host, a.Cfg.Server.Port))
}
