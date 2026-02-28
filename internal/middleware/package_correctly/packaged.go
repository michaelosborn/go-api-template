package package_correctly

import (
	"bytes"
	"compress/gzip"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"io"
	"strings"

	"bonnet/api/internal/models"

	"github.com/gofiber/fiber/v3"
	"github.com/hashicorp/go-msgpack/codec"
)

var mh codec.MsgpackHandle

type PackagerConfig struct {
	Environment string // "dev", "development", "local", "staging", "production", "prod"
}

// Response wraps the response body with metadata
type Response struct {
	Status int         `codec:"status"`
	Body   interface{} `codec:"body"`
}

// encrypt encrypts data using AES-GCM with the derived key
func encrypt(data []byte, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	// Prepend nonce to ciphertext so receiver can decrypt
	ciphertext := gcm.Seal(nonce, nonce, data, nil)
	return ciphertext, nil
}

func NewPackager(config ...PackagerConfig) fiber.Handler {
	isLocal := false
	if len(config) > 0 {
		env := strings.ToLower(config[0].Environment)
		isLocal = env == "dev" || env == "development" || env == "local"
	}
	if isLocal {
		return func(c fiber.Ctx) error {
			// Bypass encoding for local/dev environment
			return c.Next()
		}
	}
	return func(c fiber.Ctx) error {
		// Execute the next handler in the chain
		err := c.Next()
		if err != nil {
			return err
		}

		// Get the response body
		body := c.Response().Body()
		if len(body) == 0 {
			return nil
		}

		// Get the verified user's subject as the encryption key
		user := models.GetVerifiedUser(c)
		if user == nil {
			return c.Status(fiber.StatusUnauthorized).SendString("Unauthorized")
		}
		subjectHash := sha256.Sum256([]byte(user.Subject))
		key := subjectHash[:]

		// Create response wrapper
		resp := Response{
			Status: c.Response().StatusCode(),
			Body:   body,
		}

		// Encode response using msgpack
		var buf bytes.Buffer
		enc := codec.NewEncoder(&buf, &mh)
		if err := enc.Encode(resp); err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString("Failed to encode response")
		}

		encrypted, err := encrypt(buf.Bytes(), key)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString("Failed to encrypt response")
		}

		// Compress encrypted payload into a separate buffer, then replace the response body
		var gzBuf bytes.Buffer
		gz := gzip.NewWriter(&gzBuf)
		if _, err := gz.Write(encrypted); err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString("Failed to compress response")
		}
		if err := gz.Close(); err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString("Failed to close gzip writer")
		}

		c.Set("Content-Type", "application/x-msgpack")
		c.Set("Content-Encoding", "gzip")
		return c.Send(gzBuf.Bytes())
	}
}
