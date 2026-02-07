package middlewares

import (
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/Mubarik-Siraji/capstone-project/infra"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)


func Authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {

		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "missing authentication header",
				"is_success": false,
			})
			return
		}

		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "invalid authentication header",
				"is_success": false,
			})
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

		secret := []byte(infra.Configurations.AccsessJwtToKenSecret)
		token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
			return secret, nil
		})

	

	if err != nil || !token.Valid {
	if err != nil {
		fmt.Println(err.Error())
	}
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
		"message": "unauthorized",
		"is_success": false,
	})
	return
}


		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "unauthorized",
				"is_success": false,
			})
			return
		}

		email := claims["sub"]
 		c.Set("email", email)
		slog.Info("Logged in user", "email", email)

		c.Next()
	}
}


func RefreshAuthenticate() gin.HandlerFunc {
	return func(c *gin.Context) {

		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "missing authentication header",
				"is_success": false,
			})
			return
		}

		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "invalid authentication header",
				"is_success": false,
			})
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

		secret := []byte(infra.Configurations.RefreshJwtToKenSecret)
		token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
			return secret, nil
		})

	

	if err != nil || !token.Valid {
	if err != nil {
		fmt.Println(err.Error())
	}
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
		"message": "unauthorized",
		"is_success": false,
	})
	return
}


		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "unauthorized",
				"is_success": false,
			})
			return
		}

		email := claims["sub"]
		role := claims["role"]

		
 		c.Set("email", email)
		c.Set("role", role)


		slog.Info("Logged in user", "email", email)

		c.Next()
	}
}
