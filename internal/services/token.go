package services

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"example/auth_module/internal/config"
	"example/auth_module/internal/models"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type TokenClaims struct {
	UserID string `json:"user_id"`
	jwt.RegisteredClaims
}

func GenAccessToken(userID string, cfg *config.Config) (string, error) {
	claims := TokenClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(cfg.AccessTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(cfg.AccessSecret))
}

func GenRefreshToken(userID string, cfg *config.Config) (string, *models.RefreshToken, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(cfg.RefreshTTL).Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	refreshTokenStr, err := token.SignedString([]byte(cfg.RefreshSecret))
	if err != nil {
		return "", nil, err
	}

	u, err := uuid.Parse(userID)
	if err != nil {
		return "", nil, err
	}
	refreshToken := &models.RefreshToken{
		UserID:    u,
		TokenHash: hashToken(refreshTokenStr),
		ExpiresAt: time.Now().Add(cfg.RefreshTTL),
		CreatedAt: time.Now(),
	}

	return refreshTokenStr, refreshToken, nil
}

func ParseToken(tokenStr string, cfg *config.Config) (*TokenClaims, error) {
	token, err := jwt.ParseWithClaims(
		tokenStr,
		&TokenClaims{},
		func(token *jwt.Token) (interface{}, error) {
			return []byte(cfg.AccessSecret), nil
		},
	)

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*TokenClaims)

	if !ok || !token.Valid {
		return nil, errors.New("invalid token claims")
	}

	return claims, nil
}

func ParseRefreshToken(tokenStr string, cfg *config.Config) (*TokenClaims, error) {
	token, err := jwt.ParseWithClaims(
		tokenStr,
		&TokenClaims{},
		func(token *jwt.Token) (interface{}, error) {
			return []byte(cfg.RefreshSecret), nil
		},
	)

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*TokenClaims)

	if !ok || !token.Valid {
		return nil, errors.New("invalid token claims")
	}

	return claims, nil
}

func hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

//func GenTokens
