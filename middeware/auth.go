package middeware

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/oauth2/authhandler"
)

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
		tokenString := r.Header.Get("Autorization")
		if tokenString == ""{
			http.Error(w, "missing token", http.StatusUnauthorized)
			return 

		}

		token := strings.TrimPrefix(tokenString, "Bearer" )

		_, err := VerifyJWT(token)
		if err != nil {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return 
		}
		next.ServeHTTP(w, r)
	})
}

func GenerateJWT(userID string) (string, error){
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"userID" : userID,
		"exp" : time.Now().Add(time.Hour * 24).Unix(),
	})

	jwtSecret := os.Getenv("JWT_SECRET")

	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		return  "", err 
	}
	return  tokenString, nil 
}

func VerifyJWT(tokenString string) (*jwt.Token, error){
	jwtSecret := os.Getenv("JWT_SECRET")

	token, err := jwt.Parse(tokenString, func(token *jwt.Token)(any, error){
		if _,ok := token.Method.(*jwt.SigningMethodHMAC);!ok {
			return nil, fmt.Errorf("unxpected signing mothod: %v", token.Header["alg"])
		} 
		return jwtSecret, nil 
	})
	if err != nil {
		return  nil, err
	}
	return token, nil 
}

func GetUserIDfromToken(r *http.Request)(uint, error){
	authHeader:= r.Header.Get("Authorization")
	if authHeader == ""{
		return 0, fmt.Errorf("authorization header is required")
	}

}