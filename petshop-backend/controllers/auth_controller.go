package controllers

import (
    "net/http"
    "petshop-backend/config"
    "petshop-backend/models"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v5"
)

type LoginRequest struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}

func Login(c *gin.Context) {
    var req LoginRequest

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"message": "Format login salah"})
        return
    }

    var user models.User
    result := config.DB.Where("email = ?", req.Email).First(&user)

    if result.Error != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"message": "Email atau password salah"})
        return
    }

    if user.Password != req.Password {
        c.JSON(http.StatusUnauthorized, gin.H{"message": "Email atau password salah"})
        return
    }

    claims := jwt.MapClaims{
        "id_user": float64(user.ID), // PASTIKAN float64
        "role":    user.Role,
        "exp":     time.Now().Add(time.Hour * 2).Unix(),
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    tokenString, err := token.SignedString(config.JWT_SECRET)
    
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal membuat token"})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Login berhasil",
        "token":   tokenString,
        "role":    user.Role,
    })
}