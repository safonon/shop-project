package authorization

import (
	"errors"
	"github.com/golang-jwt/jwt/v4"
	"time"
)

func GenerateToken(userID string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": userID,
		"exp": time.Now().Add(time.Hour * 24 * 30).Unix(),
	})
	tokenString, err := token.SignedString([]byte("324gfgtrh"))
	if err != nil {
		return "", errors.New("failed to generate token")
	}
	return tokenString, nil
}
