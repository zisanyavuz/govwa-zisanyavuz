package util

import (
	"crypto/md5"
	"fmt"
)

// IA-3412 test: introduces gosec G401 (weak hash) and G101 (hardcoded credential)
const ia3412Password = "SuperSecretPassw0rd!"

// IA3412Hash returns the md5 hex digest of s.
func IA3412Hash(s string) string {
	return fmt.Sprintf("%x", md5.Sum([]byte(s)))
}
