package controllers

import (
	"net/http"
	"petshop-backend/config"
	"petshop-backend/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetLayanan(c *gin.Context) {
	var layanan []models.Layanan

	if err := config.DB.Find(&layanan).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal mengambil data layanan",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": layanan,
	})
}

func GetLayananByID(c *gin.Context) {
	var layanan models.Layanan
	id := c.Param("id")

	if err := config.DB.First(&layanan, "id_layanan = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Layanan tidak ditemukan",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": layanan,
	})
}

func CreateLayanan(c *gin.Context) {
	var layanan models.Layanan

	if err := c.ShouldBindJSON(&layanan); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := config.DB.Create(&layanan).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal menambahkan layanan",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Layanan berhasil ditambahkan",
		"data":    layanan,
	})
}

func UpdateLayanan(c *gin.Context) {
	id := c.Param("id")
	var layanan models.Layanan

	// Konversi ID ke uint
	idUint, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "ID layanan tidak valid",
		})
		return
	}

	if err := config.DB.First(&layanan, "id_layanan = ?", uint(idUint)).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Layanan tidak ditemukan",
		})
		return
	}

	type UpdateLayananRequest struct {
		Nama  string `json:"nama"`
		Harga int    `json:"harga"`
	}

	var req UpdateLayananRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	layanan.Nama = req.Nama
	layanan.Harga = req.Harga

	if err := config.DB.Save(&layanan).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Gagal memperbarui layanan",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Layanan berhasil diperbarui",
		"data":    layanan,
	})
}

func DeleteLayanan(c *gin.Context) {
	id := c.Param("id")
	var layanan models.Layanan

	// Konversi ID ke uint
	idUint, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "ID layanan tidak valid",
		})
		return
	}

	if err := config.DB.First(&layanan, "id_layanan = ?", uint(idUint)).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Layanan tidak ditemukan",
		})
		return
	}

	if err := config.DB.Delete(&layanan).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Gagal menghapus layanan",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Layanan berhasil dihapus",
	})
}
