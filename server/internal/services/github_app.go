package services

import (
	"crypto/rsa"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func CreateAppJWT() (string, error) {
	appID := os.Getenv("GITHUB_APP_ID")
	keyPath := os.Getenv("GITHUB_PRIVATE_KEY_PATH")

	if appID == "" || keyPath == "" {
		return "", fmt.Errorf("missing GitHub App environment variables")
	}

	keyData, err := os.ReadFile(keyPath)
	if err != nil {
		return "", err
	}

	privateKey, err := jwt.ParseRSAPrivateKeyFromPEM(keyData)
	if err != nil {
		return "", err
	}

	claims := jwt.MapClaims{
		"iat": time.Now().Add(-time.Minute).Unix(),
		"exp": time.Now().Add(9 * time.Minute).Unix(),
		"iss": appID,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)

	signedToken, err := token.SignedString(privateKey)

	if err != nil {
		return "", err
	}

	return signedToken, nil
}

var _ *rsa.PrivateKey
