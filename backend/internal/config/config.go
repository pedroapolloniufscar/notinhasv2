package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	DatabaseURL     string
	JWTSecret       string
	JWTExpiryHours  int
	WhatsAppUseMock bool
	Port            string
	TermsVersion    string
	PolicyVersion   string
}

func Load() (*Config, error) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}

	jwtExpiry := 8
	if v := os.Getenv("JWT_EXPIRY_HOURS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return nil, fmt.Errorf("JWT_EXPIRY_HOURS must be an integer: %w", err)
		}
		jwtExpiry = n
	}

	useMock := true
	if v := os.Getenv("WHATSAPP_USE_MOCK"); v == "false" {
		useMock = false
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	termsVersion := os.Getenv("TERMS_VERSION")
	if termsVersion == "" {
		termsVersion = "v1.0"
	}

	policyVersion := os.Getenv("POLICY_VERSION")
	if policyVersion == "" {
		policyVersion = "v1.0"
	}

	return &Config{
		DatabaseURL:     dbURL,
		JWTSecret:       jwtSecret,
		JWTExpiryHours:  jwtExpiry,
		WhatsAppUseMock: useMock,
		Port:            port,
		TermsVersion:    termsVersion,
		PolicyVersion:   policyVersion,
	}, nil
}
