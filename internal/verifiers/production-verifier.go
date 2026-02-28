package verifiers

import (
	"context"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
)

func NewProductionVerifier(secret string) func(ctx context.Context, token string) (map[string]interface{}, error) {
	return func(ctx context.Context, token string) (map[string]interface{}, error) {
		return ProductionVerifier(ctx, token, secret)
	}
}

func ProductionVerifier(ctx context.Context, token string, secret string) (map[string]interface{}, error) {

	if secret == "" {
		return nil, fmt.Errorf("JWT_SECRET not set")
	}

	parsed, err := jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("invalid claims type")
	}

	return map[string]interface{}(claims), nil
}
