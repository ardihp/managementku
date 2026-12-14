package middlewares

import (
	"kanban-board/backend-api/config"
	"kanban-board/backend-api/helpers"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var jwtKey = []byte(config.GetEnv("JWT_SECRET", "secret_key"))

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")

		if tokenString == "" {
			helpers.SendError(c, http.StatusUnauthorized, "Token is required", nil)
			c.Abort()
			return
		}

		tokenString = strings.TrimPrefix(tokenString, "Bearer ")

		claims := &helpers.MyCustomClaims{}

		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			return jwtKey, nil
		})

		if err != nil || !token.Valid {
			helpers.SendError(c, http.StatusUnauthorized, "Invalid Token", err)
			c.Abort()
			return
		}

		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			helpers.SendError(c, http.StatusUnauthorized, "Invalid Signing Method", err)
			c.Abort()
			return
		}

		c.Set("username", claims.Subject)
		c.Set("client_id", claims.UserID)

		c.Next()
	}
}
