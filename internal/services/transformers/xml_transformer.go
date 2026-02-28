package transformers

import "github.com/gofiber/fiber/v3"

type XMLTransformer struct{}

func NewXMLTransformer() *XMLTransformer { return &XMLTransformer{} }

func (t *XMLTransformer) ContentType() string { return "application/xml" }

func (t *XMLTransformer) Write(ctx fiber.Ctx, data any) error {
	return ctx.XML(data)
}
