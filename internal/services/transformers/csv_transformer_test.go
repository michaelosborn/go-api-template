package transformers_test

import (
	"bonnet/api/internal/services/transformers"
	"encoding/csv"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
)

// mockCSV is a simple CSVMarshaler for testing.
type mockCSV struct {
	headers []string
	rows    [][]string
}

func (m mockCSV) CSVHeaders() []string { return m.headers }
func (m mockCSV) CSVRows() [][]string  { return m.rows }

func TestCSVTransformer_ContentType(t *testing.T) {
	tr := transformers.NewCSVTransformer()
	if tr.ContentType() != "text/csv" {
		t.Errorf("got %q, want text/csv", tr.ContentType())
	}
}

func TestCSVTransformer_Write(t *testing.T) {
	data := mockCSV{
		headers: []string{"id", "name"},
		rows: [][]string{
			{"1", "Apples"},
			{"2", "Bananas"},
		},
	}

	app := fiber.New()
	app.Get("/", func(c fiber.Ctx) error {
		return transformers.NewCSVTransformer().Write(c, data)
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

	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/csv") {
		t.Errorf("Content-Type=%q, want text/csv", ct)
	}

	body, _ := io.ReadAll(resp.Body)
	records, err := csv.NewReader(strings.NewReader(string(body))).ReadAll()
	if err != nil {
		t.Fatalf("csv parse error: %v", err)
	}

	if len(records) != 3 { // header + 2 rows
		t.Fatalf("got %d records, want 3", len(records))
	}
	if records[0][0] != "id" || records[0][1] != "name" {
		t.Errorf("unexpected headers: %v", records[0])
	}
	if records[1][1] != "Apples" || records[2][1] != "Bananas" {
		t.Errorf("unexpected rows: %v", records[1:])
	}
}

func TestCSVTransformer_Write_NonCSVMarshaler_Returns406(t *testing.T) {
	app := fiber.New()
	app.Get("/", func(c fiber.Ctx) error {
		return transformers.NewCSVTransformer().Write(c, struct{ Name string }{"x"})
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test error: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotAcceptable {
		t.Errorf("status=%d, want 406", resp.StatusCode)
	}
}
