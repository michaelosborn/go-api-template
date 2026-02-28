package transformers_test

import (
	"bonnet/api/internal/services/transformers"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func TestJSONTransformer_ContentType(t *testing.T) {
	tr := transformers.NewJSONTransformer()
	if tr.ContentType() != "application/json" {
		t.Errorf("got %q, want application/json", tr.ContentType())
	}
}

func TestJSONTransformer_Write(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
	}
	data := payload{Name: "test-product"}

	app := fiber.New()
	app.Get("/", func(c fiber.Ctx) error {
		return transformers.NewJSONTransformer().Write(c, data)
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
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("unmarshal error: %v — body: %s", err, body)
	}
	if got.Name != data.Name {
		t.Errorf("Name=%q, want %q", got.Name, data.Name)
	}
}
