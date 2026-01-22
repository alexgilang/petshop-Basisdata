package controllers

import (
	"net/http"
	"strconv"

	"petshop-backend/config"
	"petshop-backend/models"

	"github.com/gin-gonic/gin"
)

func GetProduk(c *gin.Context) {
	var produk []models.Produk

	if err := config.DB.Find(&produk).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal mengambil data produk",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": produk,
	})
}

func GetProdukByID(c *gin.Context) {
	var produk models.Produk
	id := c.Param("id")

	// Konversi ID ke uint
	idUint, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "ID produk tidak valid",
		})
		return
	}

	if err := config.DB.First(&produk, "id_produk = ?", uint(idUint)).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Produk tidak ditemukan",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": produk,
	})
}

func CreateProduk(c *gin.Context) {
	var produk models.Produk

	if err := c.ShouldBindJSON(&produk); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Validasi stok tidak negatif
	if produk.Stok < 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Stok tidak boleh negatif",
		})
		return
	}

	if err := config.DB.Create(&produk).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Gagal menambahkan produk: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Produk berhasil ditambahkan",
		"data":    produk,
	})
}

func UpdateProduk(c *gin.Context) {
	id := c.Param("id")
	var produk models.Produk

	// Konversi ID ke uint
	idUint, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "ID produk tidak valid",
		})
		return
	}

	if err := config.DB.First(&produk, "id_produk = ?", uint(idUint)).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Produk tidak ditemukan",
		})
		return
	}

	// Buat struct untuk update request
	type UpdateProdukRequest struct {
		Nama     string  `json:"nama"`
		Kategori string  `json:"kategori"`
		Harga    float64 `json:"harga"`
		Stok     int     `json:"stok"`
	}

	var req UpdateProdukRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Update field
	produk.Nama = req.Nama
	produk.Kategori = req.Kategori
	produk.Harga = req.Harga
	produk.Stok = req.Stok

	if err := config.DB.Save(&produk).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Gagal memperbarui produk: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Produk berhasil diperbarui",
		"data":    produk,
	})
}

func DeleteProduk(c *gin.Context) {
	id := c.Param("id")
	var produk models.Produk

	// Konversi ID ke uint
	idUint, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "ID produk tidak valid",
		})
		return
	}

	if err := config.DB.First(&produk, "id_produk = ?", uint(idUint)).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Produk tidak ditemukan",
		})
		return
	}

	if err := config.DB.Delete(&produk).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Gagal menghapus produk: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Produk berhasil dihapus",
	})
}
