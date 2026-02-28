package package_correctly

import "github.com/gofiber/fiber/v3"

type Config struct {
	// Add configuration fields if needed
	IsLocal bool
}

func New(config ...Config) fiber.Handler {
	if len(config) > 0 && config[0].IsLocal {
		return func(c fiber.Ctx) error {
			// Bypass checks for local environment
			return c.Next()
		}
	}
	return func(c fiber.Ctx) error {

		// need to check to see if the incoming request is encrypted correctly

		return c.Next()
	}
}
