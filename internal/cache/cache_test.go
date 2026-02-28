package cache

import (
	"errors"
	"testing"
)

func TestGetTyped_CacheMiss_Success(t *testing.T) {
	c := NewCache()
	called := 0

	val, err := GetTyped(c, "key", func() (string, error) {
		called++
		return "hello", nil
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != "hello" {
		t.Errorf("val=%q, want hello", val)
	}
	if called != 1 {
		t.Errorf("fetch called %d times, want 1", called)
	}
}

func TestGetTyped_CacheHit_DoesNotRefetch(t *testing.T) {
	c := NewCache()
	called := 0

	GetTyped(c, "key", func() (string, error) { called++; return "hello", nil })
	val, err := GetTyped(c, "key", func() (string, error) { called++; return "other", nil })

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != "hello" {
		t.Errorf("val=%q, want hello (cached)", val)
	}
	if called != 1 {
		t.Errorf("fetch called %d times, want 1", called)
	}
}

func TestGetTyped_FetchError_ReturnsError(t *testing.T) {
	c := NewCache()
	fetchErr := errors.New("db unavailable")

	_, err := GetTyped(c, "key", func() (string, error) {
		return "", fetchErr
	})

	if !errors.Is(err, fetchErr) {
		t.Errorf("err=%v, want %v", err, fetchErr)
	}
}

func TestGetTyped_TypeAssertionFailure_ReturnsError(t *testing.T) {
	c := NewCache()
	// Seed cache with a string value under the key.
	c.store["key"] = "wrong-type"

	// Now try to retrieve it as an int.
	_, err := GetTyped(c, "key", func() (int, error) { return 0, nil })
	if err == nil {
		t.Fatal("expected error for type assertion failure, got nil")
	}
}
