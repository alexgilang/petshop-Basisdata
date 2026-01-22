package controllers

import (
	"net/http"
	"petshop-backend/config"
	"petshop-backend/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PelangganResponse struct {
	ID     uint   `json:"id_pelanggan"`
	Nama   string `json:"nama_pelanggan"`
	NoHP   string `json:"no_hp"`
	Alamat string `json:"alamat"`
}

func GetPelanggan(c *gin.Context) {
	var pelanggan []models.Pelanggan
	if err := config.DB.Find(&pelanggan).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal mengambil data pelanggan",
			"error":   err.Error(),
		})
		return
	}

	// Format response
	var response []PelangganResponse
	for _, p := range pelanggan {
		response = append(response, PelangganResponse{
			ID:     p.ID,
			Nama:   p.Nama,
			NoHP:   p.NoHP,
			Alamat: p.Alamat,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   response,
	})
}

func GetPelangganByID(c *gin.Context) {
	var pelanggan models.Pelanggan
	id := c.Param("id")

	idUint, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "ID pelanggan tidak valid",
		})
		return
	}

	if err := config.DB.First(&pelanggan, "id_pelanggan = ?", uint(idUint)).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Pelanggan tidak ditemukan",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": PelangganResponse{
			ID:     pelanggan.ID,
			Nama:   pelanggan.Nama,
			NoHP:   pelanggan.NoHP,
			Alamat: pelanggan.Alamat,
		},
	})
}

func CreatePelanggan(c *gin.Context) {
	var input struct {
		Nama   string `json:"nama" binding:"required"`
		NoHP   string `json:"no_hp" binding:"required"`
		Alamat string `json:"alamat" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Data tidak valid",
			"error":   err.Error(),
		})
		return
	}

	pelanggan := models.Pelanggan{
		Nama:   input.Nama,
		NoHP:   input.NoHP,
		Alamat: input.Alamat,
	}

	if err := config.DB.Create(&pelanggan).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal menambahkan pelanggan",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Pelanggan berhasil ditambahkan",
		"data": PelangganResponse{
			ID:     pelanggan.ID,
			Nama:   pelanggan.Nama,
			NoHP:   pelanggan.NoHP,
			Alamat: pelanggan.Alamat,
		},
	})
}

func UpdatePelanggan(c *gin.Context) {
	id := c.Param("id")
	var pelanggan models.Pelanggan

	idUint, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "ID pelanggan tidak valid",
		})
		return
	}

	if err := config.DB.First(&pelanggan, "id_pelanggan = ?", uint(idUint)).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Pelanggan tidak ditemukan",
		})
		return
	}

	var input struct {
		Nama   string `json:"nama"`
		NoHP   string `json:"no_hp"`
		Alamat string `json:"alamat"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Data tidak valid",
			"error":   err.Error(),
		})
		return
	}

	if input.Nama != "" {
		pelanggan.Nama = input.Nama
	}
	if input.NoHP != "" {
		pelanggan.NoHP = input.NoHP
	}
	if input.Alamat != "" {
		pelanggan.Alamat = input.Alamat
	}

	if err := config.DB.Save(&pelanggan).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal memperbarui pelanggan",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Pelanggan berhasil diperbarui",
		"data": PelangganResponse{
			ID:     pelanggan.ID,
			Nama:   pelanggan.Nama,
			NoHP:   pelanggan.NoHP,
			Alamat: pelanggan.Alamat,
		},
	})
}

func DeletePelanggan(c *gin.Context) {
	id := c.Param("id")
	var pelanggan models.Pelanggan

	idUint, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "ID pelanggan tidak valid",
		})
		return
	}

	if err := config.DB.First(&pelanggan, "id_pelanggan = ?", uint(idUint)).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Pelanggan tidak ditemukan",
		})
		return
	}

	if err := config.DB.Delete(&pelanggan).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal menghapus pelanggan",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Pelanggan berhasil dihapus",
	})
}
