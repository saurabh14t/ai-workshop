package services

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type AdminService struct {
	password string
	secret   string
}

func NewAdminService(password string) *AdminService {
	return &AdminService{
		password: password,
		secret:   "appdirect-workshop-secret-key-change-in-production",
	}
}

func (s *AdminService) ValidatePassword(password string) bool {
	return s.password == password
}

func (s *AdminService) GenerateToken() (string, error) {
	claims := jwt.MapClaims{
		"admin": true,
		"exp":   time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.secret))
}

func (s *AdminService) ValidateToken(tokenString string) bool {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.secret), nil
	})

	if err != nil {
		return false
	}

	return token.Valid
}

