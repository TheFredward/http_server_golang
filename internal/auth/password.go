package auth

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func HashPassword(password string) (string, error) {
	hash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return "", err
	}
	return hash, nil
}

func CheckPasswordHahs(password, hash string) (bool, error) {
	result, err := argon2id.ComparePasswordAndHash(password, hash)
	if err != nil {
		return result, err
	}
	return result, nil
}

func MakeJWT(userID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	claims := jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiresIn)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		NotBefore: jwt.NewNumericDate(time.Now()),
		Subject:   userID.String(),
		Issuer:    "chirpy-access",
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signStrng, err := token.SignedString([]byte(tokenSecret))
	if err != nil {
		return "", err
	}
	return signStrng, nil
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {
	claimStruct := jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(tokenString, &claimStruct, func(token *jwt.Token) (any, error) {
		return []byte(tokenSecret), nil
	})
	if err != nil {
		return uuid.UUID{}, err
	}
	if claims, ok := token.Claims.(*jwt.RegisteredClaims); ok {
		foundUser, err := uuid.Parse(claims.Subject)
		if err != nil {
			return uuid.UUID{}, err
		}
		return foundUser, nil
	}
	return uuid.UUID{}, errors.New("Unknown claims type")
}

func GetBearerToken(headers http.Header) (string, error) {
	foundHeader := headers.Get("Authorization")
	if foundHeader == "" {
		return "", errors.New("Failed to find Authorization header")
	}
	rmPrefixHeader := strings.TrimPrefix(foundHeader, "Bearer ")
	cleanedHeader := strings.TrimSpace(rmPrefixHeader)
	return cleanedHeader, nil
}
