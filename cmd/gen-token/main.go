package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/sevladev/go-api-gateway/internal/auth"
)

func main() {
	userID := flag.String("user", "user-123", "user ID (sub claim)")
	issuer := flag.String("issuer", "go-api-gateway", "issuer (iss claim)")
	ttl := flag.Duration("ttl", time.Hour, "token TTL")
	flag.Parse()

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Fatal("JWT_SECRET env var is required")
	}

	claims := map[string]any{
		"sub": *userID,
		"iss": *issuer,
		"exp": time.Now().Add(*ttl).Unix(),
	}

	token, err := auth.Sign(claims, []byte(secret))
	if err != nil {
		log.Fatalf("failed to sign token: %v", err)
	}

	fmt.Println(token)
}
