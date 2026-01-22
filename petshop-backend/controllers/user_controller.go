package controllers

import (
	"net/http"
	"petshop-backend/config"
	"petshop-backend/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

// GetUsers - Get all users (admin only)
func GetUsers(c *gin.Context) {
	var users []models.User

	if err := config.DB.Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal mengambil data users",
		})
		return
	}

	// Hide password from response
	var response []map[string]interface{}
	for _, user := range users {
		response = append(response, map[string]interface{}{
			"id":           user.ID,
			"id_pelanggan": user.IDPelanggan,
			"email":        user.Email,
			"role":         user.Role,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   response,
	})
}

// CreateUser - Create new user (admin only)
func CreateUser(c *gin.Context) {
	var input struct {
		Email       string `json:"email" binding:"required"`
		Password    string `json:"password" binding:"required"`
		Role        string `json:"role" binding:"required"`
		IDPelanggan uint   `json:"id_pelanggan"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Data tidak valid",
			"error":   err.Error(),
		})
		return
	}

	// Check if email already exists
	var existingUser models.User
	if err := config.DB.Where("email = ?", input.Email).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Email sudah terdaftar",
		})
		return
	}

	// Validate role
	validRoles := map[string]bool{
		"admin":    true,
		"kasir":    true,
		"customer": true,
	}
	if !validRoles[input.Role] {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Role tidak valid. Pilih: admin, kasir, atau customer",
		})
		return
	}

	user := models.User{
		Email:       input.Email,
		Password:    input.Password, // NOTE: Dalam produksi, hash password dulu!
		Role:        input.Role,
		IDPelanggan: input.IDPelanggan,
	}

	if err := config.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal membuat user",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "User berhasil dibuat",
		"data": map[string]interface{}{
			"id":           user.ID,
			"email":        user.Email,
			"role":         user.Role,
			"id_pelanggan": user.IDPelanggan,
		},
	})
}

// UpdateUser - Update user (admin only)
func UpdateUser(c *gin.Context) {
	id := c.Param("id")
	var user models.User

	// Convert ID
	idUint, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "ID user tidak valid",
		})
		return
	}

	// Find user
	if err := config.DB.First(&user, "id_user = ?", uint(idUint)).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "User tidak ditemukan",
		})
		return
	}

	var input struct {
		Email       string `json:"email"`
		Password    string `json:"password"`
		Role        string `json:"role"`
		IDPelanggan uint   `json:"id_pelanggan"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Data tidak valid",
			"error":   err.Error(),
		})
		return
	}

	// Check if email already exists (for other users)
	if input.Email != "" && input.Email != user.Email {
		var existingUser models.User
		if err := config.DB.Where("email = ? AND id_user != ?", input.Email, user.ID).First(&existingUser).Error; err == nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  "error",
				"message": "Email sudah digunakan oleh user lain",
			})
			return
		}
		user.Email = input.Email
	}

	if input.Password != "" {
		user.Password = input.Password // NOTE: Hash password in production!
	}

	if input.Role != "" {
		// Validate role
		validRoles := map[string]bool{
			"admin":    true,
			"kasir":    true,
			"customer": true,
		}
		if !validRoles[input.Role] {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  "error",
				"message": "Role tidak valid",
			})
			return
		}
		user.Role = input.Role
	}

	if input.IDPelanggan != 0 {
		user.IDPelanggan = input.IDPelanggan
	}

	if err := config.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal memperbarui user",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "User berhasil diperbarui",
		"data": map[string]interface{}{
			"id":           user.ID,
			"email":        user.Email,
			"role":         user.Role,
			"id_pelanggan": user.IDPelanggan,
		},
	})
}

// DeleteUser - Delete user (admin only)
func DeleteUser(c *gin.Context) {
	id := c.Param("id")
	var user models.User

	// Convert ID
	idUint, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "ID user tidak valid",
		})
		return
	}

	// Find user
	if err := config.DB.First(&user, "id_user = ?", uint(idUint)).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "User tidak ditemukan",
		})
		return
	}

	// Prevent deleting the last admin
	if user.Role == "admin" {
		var adminCount int64
		config.DB.Model(&models.User{}).Where("role = ?", "admin").Count(&adminCount)
		if adminCount <= 1 {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  "error",
				"message": "Tidak dapat menghapus satu-satunya admin",
			})
			return
		}
	}

	if err := config.DB.Delete(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal menghapus user",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "User berhasil dihapus",
	})
}
