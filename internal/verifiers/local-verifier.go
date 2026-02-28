package verifiers

import "context"

func LocalClientVerifier(ctx context.Context, token string) (map[string]interface{}, error) {
	//

	var claims map[string]interface{}
	claims = make(map[string]interface{})
	claims["sub"] = "test-user-id"
	claims["claims"] = map[string]interface{}{
		"type": "mobile",
	}

	return claims, nil
}

func LocalVerifier(ctx context.Context, token string) (map[string]interface{}, error) {
	//

	var claims map[string]interface{}
	claims = make(map[string]interface{})
	claims["sub"] = "test-user-id"
	claims["email"] = "osborn.michael@gmail.com"

	claims["claims"] = map[string]interface{}{
		"type": "api",
	}

	return claims, nil
}
