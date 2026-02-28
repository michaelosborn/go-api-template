package internal

import (
	"bonnet/api/internal/cache"
	"bonnet/api/internal/config"
	"bonnet/api/internal/database"
	"bonnet/api/internal/handlers"
	"bonnet/api/internal/server"
	"bonnet/api/internal/services"
	"bonnet/api/internal/services/transformers"
	"bonnet/api/internal/sqlc"

	"go.uber.org/fx"
)

type App struct {
	fxApp *fx.App
}

func NewApp() *App {
	a := &App{}

	a.fxApp = fx.New(
		fx.Provide(
			// Config
			config.NewConfig,

			// Cache
			cache.NewCache,

			// Handlers
			handlers.NewHealthHandler,
			handlers.NewVehiclesHandler,

			// Services
			services.NewJwtUserService,
			services.NewAPIResponseService,

			// Transformers — collected into the "transformers" value group
			fx.Annotate(transformers.NewJSONTransformer, fx.As(new(transformers.ResponseTransformer)), fx.ResultTags(`group:"transformers"`)),
			fx.Annotate(transformers.NewCSVTransformer, fx.As(new(transformers.ResponseTransformer)), fx.ResultTags(`group:"transformers"`)),
			fx.Annotate(transformers.NewXMLTransformer, fx.As(new(transformers.ResponseTransformer)), fx.ResultTags(`group:"transformers"`)),

			// Factory receives the full slice via the group
			fx.Annotate(transformers.NewTransformerFactory, fx.ParamTags(`group:"transformers"`)),

			// Database
			fx.Annotate(
				database.CreateConnection,
				fx.As(new(sqlc.DBTX)),
			),

			// repositories
			sqlc.New,
		),
		fx.Invoke(server.NewFiberServer),
	)
	return a
}

func (a *App) Run() {
	a.fxApp.Run()
}
