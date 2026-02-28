package transformers

import "github.com/gofiber/fiber/v3"

type JSONTransformer struct{}

func NewJSONTransformer() *JSONTransformer { return &JSONTransformer{} }

func (t *JSONTransformer) ContentType() string { return "application/json" }

func (t *JSONTransformer) Write(ctx fiber.Ctx, data any) error {
	return ctx.JSON(data)
}
