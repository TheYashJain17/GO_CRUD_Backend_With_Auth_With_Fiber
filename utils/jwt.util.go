package utils

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
)

var jwtSecret []byte

func init() {

	godotenv.Load()

	secret := os.Getenv("JWT_SECRET_KEY")

	if secret == "" {

		log.Fatalln("please provide jwt secret")
	}

	jwtSecret = []byte(secret)

	// log.Println("The loaded jwt secret is", jwtSecret)

}

func GenerateToken(userId string, email string) (string, error) {

	var expMin int

	if v := os.Getenv("JWT_EXPIRY_TIME"); v != "" {

		if iv, err := strconv.Atoi(v); err == nil {

			expMin = iv

		}

	}

	claims := jwt.MapClaims{

		"userId":    userId,
		"userEmail": email,
		"exp":       time.Now().Add(time.Duration(expMin) * time.Minute).Unix(),
		"iat":       time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(jwtSecret)

}

func ParseToken(tokenStr string) (string, string, error) {

	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {

		if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {

			return nil, jwt.ErrTokenSignatureInvalid

		}
		return jwtSecret, nil
	})
	// log.Println("The token we are getting in parse token is ", token)

	if err != nil {
		return "", "", err
	}
	if !token.Valid {

		log.Println("Is it inside !token.Valid on line 78")

		return "", "", jwt.ErrTokenInvalidId
	}

	claims, ok := token.Claims.(jwt.MapClaims)

	// log.Println("The claims we are getting are ", claims)

	if !ok {

		return "", "", jwt.ErrTokenMalformed

	}

	userId, ok := claims["userId"].(string)
	if !ok {
		return "", "", jwt.ErrTokenMalformed
	}

	userEmail, ok := claims["userEmail"].(string)
	if !ok {
		return "", "", jwt.ErrTokenMalformed
	}

	return userId, userEmail, nil

}
