package services

import (
	"bonnet/api/internal/config"
	"bonnet/api/internal/models"
	"bonnet/api/internal/services/transformers"

	"github.com/gofiber/fiber/v3"
)

type APIResponseService struct {
	config  config.Config
	factory *transformers.TransformerFactory
	user    *models.VerifiedUser
	data    interface{}
}

func NewAPIResponseService(
	config config.Config,
	factory *transformers.TransformerFactory,
) *APIResponseService {
	return &APIResponseService{
		config:  config,
		factory: factory,
	}
}

func (s *APIResponseService) WithUser(user *models.VerifiedUser) *APIResponseService {
	s.user = user
	return s
}

func (s *APIResponseService) WithData(data interface{}) *APIResponseService {
	s.data = data
	return s
}

func (s *APIResponseService) WriteTo(request fiber.Ctx) error {

	accept := request.Get(fiber.HeaderAccept, "application/json") // default to JSON if no Accept header provided
	transformer, ok := s.factory.Get(accept)
	if !ok {
		return request.Status(fiber.StatusNotAcceptable).
			JSON(fiber.Map{"error": "unsupported Accept type: " + accept})
	}

	return transformer.Write(request, s.data)

}
