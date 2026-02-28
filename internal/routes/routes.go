package routes

import (
	"bonnet/api/internal/handlers"
	"context"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/fx"
)

func NewRoutes(lc fx.Lifecycle, app *fiber.App) []interface{} {

	lc.Append(
		fx.Hook{
			OnStart: func(ctx context.Context) error {
				healthHandler := handlers.NewHealthHandler

				app.Get("/health", healthHandler().Check)

				println("route added")

				return nil
			},
			OnStop: func(ctx context.Context) error {
				return nil
			},
		},
	)

	return []interface{}{
		handlers.NewHealthHandler,
	}
}
