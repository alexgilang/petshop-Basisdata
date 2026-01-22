package controllers

import (
	"net/http"
	"petshop-backend/config"
	"petshop-backend/models"
	"time"

	"github.com/gin-gonic/gin"
)

type ProdukItem struct {
	IDProduk uint `json:"id_produk"`
	Qty      int  `json:"qty"`
}

type LayananItem struct {
	IDLayanan uint `json:"id_layanan"`
}

type TransaksiRequest struct {
	IDPelanggan uint          `json:"id_pelanggan"`
	Produk      []ProdukItem  `json:"produk"`
	Layanan     []LayananItem `json:"layanan"`
}

func CreateTransaksi(c *gin.Context) {
	var req TransaksiRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Format transaksi salah", "error": err.Error()})
		return
	}

	// Ambil ID user dari JWT middleware
	idUserInterface, exists := c.Get("id_user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "User tidak ditemukan"})
		return
	}

	// Konversi ke uint
	var idKasir uint
	switch v := idUserInterface.(type) {
	case float64:
		idKasir = uint(v)
	case uint:
		idKasir = v
	case int:
		idKasir = uint(v)
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Format ID user tidak valid"})
		return
	}

	tx := config.DB.Begin()

	// 1. Buat transaksi utama
	transaksi := models.Transaksi{
		IDPelanggan: req.IDPelanggan,
		IDKasir:     idKasir,
		Tanggal:     time.Now(),
		TotalHarga:  0,
	}

	if err := tx.Create(&transaksi).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal membuat transaksi", "error": err.Error()})
		return
	}

	total := 0

	// 2. Detail produk + update stok
	for _, item := range req.Produk {
		var produk models.Produk
		if err := tx.First(&produk, item.IDProduk).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusNotFound, gin.H{"message": "Produk tidak ditemukan", "id_produk": item.IDProduk})
			return
		}

		if produk.Stok < item.Qty {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"message": "Stok produk tidak cukup", "produk": produk.Nama, "stok_available": produk.Stok})
			return
		}

		subtotal := int(produk.Harga) * item.Qty
		total += subtotal

		detail := models.DetailTransaksiProduk{
			IDTransaksi: transaksi.ID,
			IDProduk:    produk.ID,
			Qty:         item.Qty,
			Subtotal:    subtotal,
		}

		if err := tx.Create(&detail).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal membuat detail transaksi produk", "error": err.Error()})
			return
		}

		// update stok
		if err := tx.Model(&produk).Update("stok", produk.Stok-item.Qty).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal update stok produk", "error": err.Error()})
			return
		}
	}

	// 3. Detail layanan
	for _, item := range req.Layanan {
		var layanan models.Layanan
		if err := tx.First(&layanan, item.IDLayanan).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusNotFound, gin.H{"message": "Layanan tidak ditemukan", "id_layanan": item.IDLayanan})
			return
		}

		total += layanan.Harga

		detail := models.DetailTransaksiLayanan{
			IDTransaksi: transaksi.ID,
			IDLayanan:   layanan.ID,
			Subtotal:    layanan.Harga,
		}

		if err := tx.Create(&detail).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal membuat detail transaksi layanan", "error": err.Error()})
			return
		}
	}

	// 4. Update total harga
	if err := tx.Model(&transaksi).Update("total_harga", total).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal update total transaksi", "error": err.Error()})
		return
	}

	tx.Commit()

	c.JSON(http.StatusCreated, gin.H{
		"message":      "Transaksi berhasil",
		"id_transaksi": transaksi.ID,
		"total":        total,
		"tanggal":      transaksi.Tanggal,
	})
}
