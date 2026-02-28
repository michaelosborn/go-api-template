package models

import "github.com/gofiber/fiber/v3"

type UserContextKey struct{}

type VerifiedUser struct {
	Subject string
	Email   string
	Claims  map[string]interface{}
}

// GetVerifiedUser extracts the verified user from the request context.
// Returns nil if no user is set (unauthenticated request).
func GetVerifiedUser(c fiber.Ctx) *VerifiedUser {
	if user, ok := c.Context().Value(UserContextKey{}).(*VerifiedUser); ok {
		return user
	}
	return nil
}

func (user *VerifiedUser) Can(s string) bool {

	return true
}

func (user *VerifiedUser) getClaim(key string) interface{} {
	if val, ok := user.Claims[key]; ok {
		return val
	}
	return nil
}

func (user *VerifiedUser) IsClient() bool {
	claimsVal := user.getClaim("client")
	if claimsMap, ok := claimsVal.(map[string]interface{}); ok {
		if clientVal, ok := claimsMap["client"]; ok {
			if isClient, ok := clientVal.(bool); ok {
				return isClient
			}
		}
	}
	return false
}
