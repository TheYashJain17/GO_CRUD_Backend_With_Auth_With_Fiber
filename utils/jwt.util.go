package utils

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret []byte

func init() {

	secret := os.Getenv("JWT_SECRET_KEY")

	if secret == "" {

		log.Println("please provide jwt secret")
		return

	}

	jwtSecret = []byte(secret)

}

func GenerateToken(userId string, email string) (string, error) {

	var expMin int

	if v := os.Getenv("JWT_EXPIRY_TIME"); v != "" {

		if iv, err := strconv.Atoi(v); err == nil {

			expMin = iv

		}

	}

	claims := jwt.MapClaims{

		"userId": userId,
		"email":  email,
		"exp":    time.Now().Add(time.Duration(expMin) * time.Minute).Unix(),
		"iat":    time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(jwtSecret)

}

func ParseToken(tokenStr string) (string, error) {

	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {

		if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {

			return nil, jwt.ErrTokenSignatureInvalid

		}
		return jwtSecret, nil
	})

	if err != nil {
		return "", err
	}
	if !token.Valid {
		return "", jwt.ErrTokenInvalidId
	}

	claims, ok := token.Claims.(jwt.MapClaims)

	if !ok {

		return "", jwt.ErrTokenMalformed

	}

	sub, ok := claims["sub"].(string)
	if !ok {
		return "", jwt.ErrTokenMalformed
	}
	return sub, nil

}
