package services

import (
	"bonnet/api/internal/models"

	"github.com/gofiber/fiber/v3"
)

type JwtUserService struct {
}

func NewJwtUserService() *JwtUserService {
	return &JwtUserService{}
}

func (s *JwtUserService) GetJwtUser(ctx fiber.Ctx) *models.VerifiedUser {
	return models.GetVerifiedUser(ctx)
}
