// Package middleware provides HTTP middleware components.
package middleware

import (
	"bonnet/api/internal/models"
	"context"
	"strings"

	"github.com/gofiber/fiber/v3"
)

// UserContextKey is the context key for storing verified user information.

// VerifiedUser represents the user information extracted from a verified JWT.

// JWTVerificationConfig holds configuration for the JWT verification middleware.
type JWTVerificationConfig struct {
	// Verifier is the JWT verification service
	Verifier func(ctx context.Context, token string) (map[string]interface{}, error)

	// Required indicates if authentication is required (vs optional)
	Required bool

	// Skip defines a function to skip middleware for certain requests
	Skip func(c fiber.Ctx) bool
}

// NewJWTVerification creates a new JWT verification middleware.
// The middleware extracts the JWT from the Authorization header,
// verifies it using the JWKS cache (no DB lookups), and sets user context.
func NewJWTVerification(config JWTVerificationConfig) fiber.Handler {
	return func(c fiber.Ctx) error {
		// Check if we should skip this request
		if config.Skip != nil && config.Skip(c) {
			return c.Next()
		}

		// Extract token from Authorization header
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			if config.Required {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"error": "missing authorization header",
				})
			}
			return c.Next()
		}

		// Parse Bearer token
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			if config.Required {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"error": "invalid authorization header format",
				})
			}
			return c.Next()
		}

		token := parts[1]

		// Verify token using JWKS cache (no DB lookup)
		if config.Verifier == nil {
			if config.Required {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"error": "no verifier configured",
				})
			}
			return c.Next()
		}

		claims, err := config.Verifier(c.Context(), token)
		if err != nil {
			if config.Required {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"error": "invalid token",
				})
			}
			return c.Next()
		}

		// Extract user information from claims
		user := &models.VerifiedUser{
			Claims: claims,
		}

		if sub, ok := claims["sub"].(string); ok {
			user.Subject = sub
		}
		if email, ok := claims["email"].(string); ok {
			user.Email = email
		}

		// Set user in context
		ctx := context.WithValue(c.Context(), models.UserContextKey{}, user)
		c.SetContext(ctx)

		return c.Next()
	}
}
