package transformers

import "github.com/gofiber/fiber/v3"

// ResponseTransformer writes data to a fiber response in a specific format.
type ResponseTransformer interface {
	ContentType() string
	Write(ctx fiber.Ctx, data any) error
}

// CSVMarshaler must be implemented by any data type that supports CSV serialisation.
type CSVMarshaler interface {
	CSVHeaders() []string
	CSVRows() [][]string
}

// TransformerFactory resolves a ResponseTransformer by Accept header value.
type TransformerFactory struct {
	transformers map[string]ResponseTransformer
}

// NewTransformerFactory is called by uber/fx with all transformers collected via
// the "transformers" value group.
func NewTransformerFactory(transformers []ResponseTransformer) *TransformerFactory {
	f := &TransformerFactory{transformers: make(map[string]ResponseTransformer, len(transformers))}
	for _, t := range transformers {
		f.transformers[t.ContentType()] = t
	}
	return f
}

// Get returns the transformer for the given Accept header value.
// Falls back to "application/json" for empty, "*/*", or unrecognised values.
func (f *TransformerFactory) Get(accept string) (ResponseTransformer, bool) {
	if accept == "" || accept == "*/*" {
		accept = "application/json"
	}
	t, ok := f.transformers[accept]
	return t, ok
}
