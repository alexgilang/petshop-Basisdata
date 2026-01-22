package controllers

import (
    "net/http"
    "petshop-backend/config"
    "petshop-backend/models"
    "time"

    "github.com/gin-gonic/gin"
)

type LaporanResponse struct {
    IDTransaksi   uint      `json:"id_transaksi"`
    NamaPelanggan string    `json:"nama_pelanggan"`
    NamaKasir     string    `json:"nama_kasir"`
    Tanggal       time.Time `json:"tanggal"`
    TotalHarga    int       `json:"total_harga"`
    Aktivitas     string    `json:"aktivitas"`
}

func GetLaporanTransaksi(c *gin.Context) {
    var laporan []models.LaporanTransaksi

    from := c.Query("from")
    to := c.Query("to")

    query := config.DB.Model(&models.LaporanTransaksi{})

    if from != "" && to != "" {
        fromTime, err1 := time.Parse("2006-01-02", from)
        toTime, err2 := time.Parse("2006-01-02", to)
        
        if err1 != nil || err2 != nil {
            c.JSON(http.StatusBadRequest, gin.H{
                "status": "error",
                "message": "Format tanggal salah. Gunakan format: YYYY-MM-DD",
            })
            return
        }

        toTime = toTime.Add(24 * time.Hour)
        
        query = query.Where("tanggal BETWEEN ? AND ?", fromTime, toTime)
    }

    if err := query.Find(&laporan).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "status": "error",
            "message": "Gagal mengambil data laporan",
            "error": err.Error(),
        })
        return
    }

    var response []LaporanResponse
    for _, l := range laporan {
        response = append(response, LaporanResponse{
            IDTransaksi:   l.IDTransaksi,
            NamaPelanggan: l.NamaPelanggan,
            NamaKasir:     l.NamaKasir,
            Tanggal:       l.Tanggal,
            TotalHarga:    l.TotalHarga,
            Aktivitas:     l.Aktivitas,
        })
    }

    c.JSON(http.StatusOK, gin.H{
        "status": "success",
        "data":   response,
    })
}