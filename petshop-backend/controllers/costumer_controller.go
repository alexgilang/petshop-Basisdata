package controllers

import (
	"net/http"
	"petshop-backend/config"
	"petshop-backend/models"

	"github.com/gin-gonic/gin"
)

// GetCustomerProfile - Customer lihat profil sendiri
func GetCustomerProfile(c *gin.Context) {
	userID, _ := c.Get("id_user")

	var user models.User
	var pelanggan models.Pelanggan

	// Get user data
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "User tidak ditemukan"})
		return
	}

	// Get pelanggan data if exists
	if user.IDPelanggan != 0 {
		config.DB.First(&pelanggan, user.IDPelanggan)
	}

	c.JSON(http.StatusOK, gin.H{
		"user":      user,
		"pelanggan": pelanggan,
	})
}

// UpdateCustomerProfile - Customer update profil sendiri
func UpdateCustomerProfile(c *gin.Context) {
	userID, _ := c.Get("id_user")

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "User tidak ditemukan"})
		return
	}

	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Data tidak valid"})
		return
	}

	if input.Email != "" {
		user.Email = input.Email
	}
	if input.Password != "" {
		user.Password = input.Password
	}

	config.DB.Save(&user)

	c.JSON(http.StatusOK, gin.H{
		"message": "Profil berhasil diperbarui",
		"user":    user,
	})
}

// GetCustomerTransaksi - Customer lihat riwayat transaksi sendiri
func GetCustomerTransaksi(c *gin.Context) {
	userID, _ := c.Get("id_user")

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "User tidak ditemukan"})
		return
	}

	var transaksi []models.Transaksi
	config.DB.Where("id_pelanggan = ?", user.IDPelanggan).Find(&transaksi)

	c.JSON(http.StatusOK, gin.H{
		"data": transaksi,
	})
}
