package transformers_test

import (
	"bonnet/api/internal/services/transformers"
	"testing"
)

func makeFactory() *transformers.TransformerFactory {
	return transformers.NewTransformerFactory([]transformers.ResponseTransformer{
		transformers.NewJSONTransformer(),
		transformers.NewCSVTransformer(),
		transformers.NewXMLTransformer(),
	})
}

func TestTransformerFactory_Get(t *testing.T) {
	factory := makeFactory()

	tests := []struct {
		accept    string
		wantType  string
		wantFound bool
	}{
		{"application/json", "application/json", true},
		{"text/csv", "text/csv", true},
		{"application/xml", "application/xml", true},
		{"", "application/json", true},    // empty falls back to JSON
		{"*/*", "application/json", true}, // wildcard falls back to JSON
		{"text/html", "", false},          // unsupported returns false
	}

	for _, tt := range tests {
		t.Run(tt.accept, func(t *testing.T) {
			transformer, ok := factory.Get(tt.accept)
			if ok != tt.wantFound {
				t.Fatalf("Get(%q) found=%v, want %v", tt.accept, ok, tt.wantFound)
			}
			if tt.wantFound && transformer.ContentType() != tt.wantType {
				t.Errorf("ContentType()=%q, want %q", transformer.ContentType(), tt.wantType)
			}
		})
	}
}
