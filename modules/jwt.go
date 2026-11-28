package modules

import (
	"log"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var hmacSampleSecret []byte

func TokenGeneration(id string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":  id,
		"nbf":  time.Date(2015, 10, 10, 12, 0, 0, 0, time.UTC).Unix(),
	})
	tokenString, err := token.SignedString(hmacSampleSecret)

	if err != nil {
		return "", err
	}
	return tokenString, nil

}

func TokenValidation(generated_token string) (string, error) {
	token, err := jwt.Parse(generated_token, func(token *jwt.Token) (any, error) {
		// hmacSampleSecret is a []byte containing your secret, e.g. []byte("my_secret_key")
		return hmacSampleSecret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil {
		log.Fatal(err)
	}

	claims := token.Claims.(jwt.MapClaims)
	validtoken := claims["id"].(string)
	return validtoken,  nil
}
