package middleware

import (
    "net/http"
    "petshop-backend/config"
    "strings"

    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")

        if authHeader == "" {
            c.JSON(http.StatusUnauthorized, gin.H{"message": "Token tidak ada"})
            c.Abort()
            return
        }

        tokenString := strings.Replace(authHeader, "Bearer ", "", 1)

        token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
            return config.JWT_SECRET, nil
        })

        if err != nil || !token.Valid {
            c.JSON(http.StatusUnauthorized, gin.H{"message": "Token tidak valid"})
            c.Abort()
            return
        }

        claims, ok := token.Claims.(jwt.MapClaims)
        if !ok {
            c.JSON(http.StatusUnauthorized, gin.H{"message": "Format token tidak valid"})
            c.Abort()
            return
        }

        // Type assertion yang benar
        var idUser uint
        if idFloat, ok := claims["id_user"].(float64); ok {
            idUser = uint(idFloat)
        } else {
            c.JSON(http.StatusUnauthorized, gin.H{"message": "Format user ID tidak valid"})
            c.Abort()
            return
        }

        role, _ := claims["role"].(string)

        c.Set("id_user", idUser)
        c.Set("role", role)

        c.Next()
    }
}