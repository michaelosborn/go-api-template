package verifiers

import (
	"context"
	"testing"
)

const testSecret = "frlsasTePoH2ta7U8Iji85xuwoDEchiS"
const testToken = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJhMTIxMDZmY2IzZTNkNWI2MGMwZjE3MTYzYTc2MGQzZWU4ZWRkOTllYjk2OTJkZmVkMzRmNDI0YWNkOWJmZGVjIiwiaWF0IjoxNzcyMDUwMjI4LCJleHAiOjE4MDM1ODYyMjh9.pQfhZSWpI56exXbAMNUta2_IzfOVokR94Koag9OfZqc"

func TestProductionVerifier(t *testing.T) {
	claims, err := ProductionVerifier(context.Background(), testToken, testSecret)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	sub, ok := claims["sub"].(string)
	if !ok || sub == "" {
		t.Fatalf("expected sub claim, got: %v", claims["sub"])
	}
	t.Logf("sub: %s", sub)
}

func TestProductionVerifier_InvalidToken(t *testing.T) {
	_, err := ProductionVerifier(context.Background(), "invalid.token.here", testSecret)
	if err == nil {
		t.Fatal("expected error for invalid token, got nil")
	}
}

func TestProductionVerifier_WrongSecret(t *testing.T) {
	_, err := ProductionVerifier(context.Background(), testToken, "wrongsecret")
	if err == nil {
		t.Fatal("expected error for wrong secret, got nil")
	}
}
