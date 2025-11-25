// pkg/utils/cuid.go
package utils

import (
	"crypto/rand"
	"encoding/base32"
	"fmt"
	"time"
)

// GenerateCUID generates a CUID-like ID for compatibility with Prisma
func GenerateCUID() string {
	// Create timestamp part
	timestamp := time.Now().UnixNano() / 1000000

	// Create random part
	randomBytes := make([]byte, 10)
	rand.Read(randomBytes)

	// Encode to base32 for URL-safe string
	randomStr := base32.StdEncoding.EncodeToString(randomBytes)[:16]

	return fmt.Sprintf("c%d%s", timestamp, randomStr)
}