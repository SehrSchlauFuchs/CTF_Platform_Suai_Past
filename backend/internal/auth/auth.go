package auth

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var secretKey []byte

func init() {
	key := os.Getenv("JWT_SECRET_KEY")
	if key == "" {
		key = "IWDJ*@(JD8wjad982j(*DQJJD@JDd28jad(*@JD)))"
	}
	secretKey = []byte(key)
}

func CreateAccessToken(userID uint) (string, error) {
	claims := jwt.MapClaims{
		"sub": userID,
		"exp": time.Now().Add(24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secretKey)
}

func DecodeToken(tokenString string) (uint, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return secretKey, nil
	})
	if err != nil {
		return 0, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return 0, errors.New("invalid token")
	}

	subVal, exists := claims["sub"]
	if !exists {
		return 0, errors.New("sub claim missing")
	}

	switch val := subVal.(type) {
	case float64:
		return uint(val), nil
	case int:
		return uint(val), nil
	default:
		return 0, errors.New("invalid sub claim type")
	}
}
