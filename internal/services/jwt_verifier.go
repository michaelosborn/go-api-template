package services

import (
	"bonnet/api/internal/config"
	"bonnet/api/internal/middleware"
	"bonnet/api/internal/verifiers"
	"context"

	"github.com/gofiber/fiber/v3"
)

type VerifierService struct {
	config config.Config
}

func NewVerifierService(cfg config.Config) *VerifierService {
	return &VerifierService{
		config: cfg,
	}
}

func (s *VerifierService) getJwtVerifier() func(ctx context.Context, token string) (map[string]interface{}, error) {
	if !s.config.IsDevelopment() {
		return verifiers.NewProductionVerifier(s.config.JWTSecret)
	}

	// need to have different local verifiers for different setups

	return verifiers.LocalClientVerifier
}

func (s *VerifierService) GetJWTVerificationMiddleware() fiber.Handler {
	return middleware.NewJWTVerification(
		middleware.JWTVerificationConfig{
			Required: true,
			Verifier: s.getJwtVerifier(),
		},
	)
}
