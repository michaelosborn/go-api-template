package utils

import (
	"crypto/sha1"
	"encoding/hex"
	"strings"
)

func HashString(s []string) string {
	// sha1 hash
	hash := sha1.Sum([]byte(strings.Join(s, "|")))

	// return as hexadecimal string
	return hex.EncodeToString(hash[:])
}
