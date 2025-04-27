package utils

import (
	"log"
	"os"
)

// MustGetenv fetches an environment variable or logs fatally if not set.
func MustGetenv(key string) string {
	val := os.Getenv(key)
	if val == "" {
		log.Fatalf("%s environment variable is not set", key)
	}
	return val
}
