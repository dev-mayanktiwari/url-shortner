package auth

import (
	"time"

	"github.com/dev-mayanktiwari/url-shortner/pkg/config"
	"github.com/golang-jwt/jwt/v5"
)

var (
	cfg       *config.Config
	JWTSecret string
)

func init() {
	cfg = config.LoadConfig()
	JWTSecret = cfg.JWTSecret
}

func GenerateJWT(userID int64, email string) (string, error) {
	claims := jwt.MapClaims{
		"sub":   userID,
		"email": email,
		"exp":   time.Now().Add(time.Hour * 24).Unix(), 
		"iat":   time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(JWTSecret))
}

func ParseJWT(tokenStr string) (*jwt.Token, error) {
	return jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrInvalidKeyType
		}
		return []byte(JWTSecret), nil
	})
}
