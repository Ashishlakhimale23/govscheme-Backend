package utils

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateJwtToken(userId string) (string,error){
	token := jwt.NewWithClaims(jwt.SigningMethodHS256,jwt.MapClaims{
		"userid" : userId,
		"exp" : time.Now().Add(time.Hour * 24).Unix(),
	}) 

	jwtSecret := EnvVariable("SECRET_KEY")

	tokenString , err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		return "",err
	}

	return string(tokenString),nil
}

func VerifyJwt(tokenString string) error {
   jwtSecret := EnvVariable("SECRET_KEY") 
   token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
      return jwtSecret, nil
   })
  
   if err != nil {
      return err
   }
  
   if !token.Valid {
      return fmt.Errorf("invalid token")
   }
  
   return nil
}