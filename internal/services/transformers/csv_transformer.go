package transformers

import (
	"bytes"
	"encoding/csv"

	"github.com/gofiber/fiber/v3"
)

type CSVTransformer struct{}

func NewCSVTransformer() *CSVTransformer { return &CSVTransformer{} }

func (t *CSVTransformer) ContentType() string { return "text/csv" }

func (t *CSVTransformer) Write(ctx fiber.Ctx, data any) error {
	marshaler, ok := data.(CSVMarshaler)
	if !ok {
		return ctx.Status(fiber.StatusNotAcceptable).
			JSON(fiber.Map{"error": "this endpoint does not support text/csv"})
	}

	var buf bytes.Buffer
	w := csv.NewWriter(&buf)

	if err := w.Write(marshaler.CSVHeaders()); err != nil {
		return ctx.Status(fiber.StatusInternalServerError).
			JSON(fiber.Map{"error": "failed to write CSV headers"})
	}
	if err := w.WriteAll(marshaler.CSVRows()); err != nil {
		return ctx.Status(fiber.StatusInternalServerError).
			JSON(fiber.Map{"error": "failed to write CSV rows"})
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return ctx.Status(fiber.StatusInternalServerError).
			JSON(fiber.Map{"error": "failed to flush CSV"})
	}

	ctx.Set(fiber.HeaderContentType, "text/csv; charset=utf-8")
	return ctx.SendString(buf.String())
}
