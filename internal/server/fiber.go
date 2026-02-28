package server

import (
	"bonnet/api/internal/cache"
	"bonnet/api/internal/config"
	"bonnet/api/internal/handlers"
	"context"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/compress"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/shamaton/msgpack/v2"

	"go.uber.org/fx"
)

func NewFiberServer(
	lc fx.Lifecycle,
	appCache *cache.Cache,
	cfg config.Config,
	healthHandler *handlers.HealthHandler,
	vehiclesHandler *handlers.VehiclesHandler,

) *fiber.App {

	app := fiber.New(fiber.Config{
		Immutable:      true,
		MsgPackEncoder: msgpack.Marshal,
		MsgPackDecoder: msgpack.Unmarshal,
	})

	// Enable gzip compression for responses
	app.Use(compress.New(compress.Config{
		Level: compress.LevelBestSpeed, // Good balance between speed and compression
	}))

	app.Use(cors.New())
	app.Use(logger.New())
	app.Use(limiter.New(limiter.Config{
		Max:            5,
		Expiration:     1 * time.Second,
		DisableHeaders: true,
	}))

	// uncomment and implement if you want to use MsgPack
	// packager := package_correctly.NewPackager(
	// 	package_correctly.PackagerConfig{Environment: cfg.IsLocal},
	// )

	// uncomment and implement when auth is added
	// verifierService := services.NewVerifierService(cfg)
	// jWTVerificationMiddleware := verifierService.GetJWTVerificationMiddleware()

	// Mount GoBetterAuth handler at /auth with JWT enhancer

	app.Get("/health", healthHandler.Check)

	//API
	//apiGroup := app.Group("api", packager, jWTVerificationMiddleware)
	apiGroup := app.Group("api")
	v1apiGroup := apiGroup.Group("v1")
	v1apiGroup.Get("/vehicles", vehiclesHandler.GetAllVehicles)





	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			fmt.Println("Starting fiber server on port " + cfg.Port)
			go func() {
				if err := app.Listen(":" + cfg.Port); err != nil {
					fmt.Printf("Error starting server: %v\n", err)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return app.Shutdown()
		},
	})

	return app
}
