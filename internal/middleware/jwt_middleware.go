package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// JWT secret
var jwtKey = []byte("super-secret-key")

// AuthMiddleware проверка JWT
func AuthMiddleware() gin.HandlerFunc {

	return func(c *gin.Context) {

		// получаем Authorization header
		authHeader := c.GetHeader("Authorization")

		// проверяем Bearer
		if authHeader == "" {

			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "missing token",
			})

			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(
			authHeader,
			"Bearer ",
		)

		// парсим JWT
		token, err := jwt.Parse(
			tokenString,
			func(token *jwt.Token) (interface{}, error) {
				return jwtKey, nil
			},
		)

		// если токен битый
		if err != nil || !token.Valid {

			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "invalid token",
			})

			c.Abort()
			return
		}

		// пропускаем дальше
		c.Next()
	}
}
