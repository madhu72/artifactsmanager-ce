package utils

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

// GenerateID creates a unique ID using timestamp and random bytes
func GenerateID() string {
	timestamp := time.Now().UnixNano()
	randomBytes := make([]byte, 8)
	rand.Read(randomBytes)
	return fmt.Sprintf("%d-%s", timestamp, hex.EncodeToString(randomBytes))
}

// GenerateShortID creates a shorter unique ID
func GenerateShortID() string {
	randomBytes := make([]byte, 6)
	rand.Read(randomBytes)
	return hex.EncodeToString(randomBytes)
}
