package transformers_test

import (
	"bonnet/api/internal/services/transformers"
	"encoding/xml"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func TestXMLTransformer_ContentType(t *testing.T) {
	tr := transformers.NewXMLTransformer()
	if tr.ContentType() != "application/xml" {
		t.Errorf("got %q, want application/xml", tr.ContentType())
	}
}

func TestXMLTransformer_Write(t *testing.T) {
	type payload struct {
		XMLName xml.Name `xml:"item"`
		Name    string   `xml:"name"`
	}
	data := payload{Name: "test-product"}

	app := fiber.New()
	app.Get("/", func(c fiber.Ctx) error {
		return transformers.NewXMLTransformer().Write(c, data)
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test error: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d, want 200", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	var got payload
	if err := xml.Unmarshal(body, &got); err != nil {
		t.Fatalf("xml unmarshal error: %v — body: %s", err, body)
	}
	if got.Name != data.Name {
		t.Errorf("Name=%q, want %q", got.Name, data.Name)
	}
}
