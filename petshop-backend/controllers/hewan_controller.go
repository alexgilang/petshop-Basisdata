package controllers

import (
    "net/http"
    "petshop-backend/config"
    "petshop-backend/models"
    "strconv"

    "github.com/gin-gonic/gin"
)

type HewanResponse struct {
    ID          uint   `json:"id_hewan"`
    IDPelanggan uint   `json:"id_pelanggan"`
    Jenis       string `json:"jenis_hewan"`
    Ras         string `json:"ras"`
    Umur        int    `json:"umur"`
}

func GetHewan(c *gin.Context) {
    var hewan []models.Hewan
    if err := config.DB.Find(&hewan).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "status": "error",
            "message": "Gagal mengambil data hewan",
            "error": err.Error(),
        })
        return
    }
    
    var response []HewanResponse
    for _, h := range hewan {
        response = append(response, HewanResponse{
            ID:          h.ID,
            IDPelanggan: h.IDPelanggan,
            Jenis:       h.Jenis,
            Ras:         h.Ras,
            Umur:        h.Umur,
        })
    }
    
    c.JSON(http.StatusOK, gin.H{
        "status": "success",
        "data":   response,
    })
}

func GetHewanByID(c *gin.Context) {
    var hewan models.Hewan
    id := c.Param("id")

    idUint, err := strconv.ParseUint(id, 10, 32)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "status": "error",
            "message": "ID hewan tidak valid",
        })
        return
    }

    if err := config.DB.First(&hewan, "id_hewan = ?", uint(idUint)).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{
            "status": "error",
            "message": "Hewan tidak ditemukan",
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "status": "success",
        "data": HewanResponse{
            ID:          hewan.ID,
            IDPelanggan: hewan.IDPelanggan,
            Jenis:       hewan.Jenis,
            Ras:         hewan.Ras,
            Umur:        hewan.Umur,
        },
    })
}

func CreateHewan(c *gin.Context) {
    var input struct {
        IDPelanggan uint   `json:"id_pelanggan" binding:"required"`
        Jenis       string `json:"jenis_hewan" binding:"required"`
        Ras         string `json:"ras" binding:"required"`
        Umur        int    `json:"umur" binding:"required"`
    }

    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "status": "error",
            "message": "Data tidak valid",
            "error": err.Error(),
        })
        return
    }

    // Cek apakah pelanggan ada
    var pelanggan models.Pelanggan
    if err := config.DB.First(&pelanggan, input.IDPelanggan).Error; err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "status": "error",
            "message": "Pelanggan tidak ditemukan",
        })
        return
    }

    hewan := models.Hewan{
        IDPelanggan: input.IDPelanggan,
        Jenis:       input.Jenis,
        Ras:         input.Ras,
        Umur:        input.Umur,
    }

    if err := config.DB.Create(&hewan).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "status": "error",
            "message": "Gagal menambahkan hewan",
            "error": err.Error(),
        })
        return
    }

    c.JSON(http.StatusCreated, gin.H{
        "status": "success",
        "message": "Hewan berhasil ditambahkan",
        "data": HewanResponse{
            ID:          hewan.ID,
            IDPelanggan: hewan.IDPelanggan,
            Jenis:       hewan.Jenis,
            Ras:         hewan.Ras,
            Umur:        hewan.Umur,
        },
    })
}

func UpdateHewan(c *gin.Context) {
    id := c.Param("id")
    var hewan models.Hewan

    idUint, err := strconv.ParseUint(id, 10, 32)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "status": "error",
            "message": "ID hewan tidak valid",
        })
        return
    }

    if err := config.DB.First(&hewan, "id_hewan = ?", uint(idUint)).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{
            "status": "error",
            "message": "Hewan tidak ditemukan",
        })
        return
    }

    var input struct {
        IDPelanggan uint   `json:"id_pelanggan"`
        Jenis       string `json:"jenis_hewan"`
        Ras         string `json:"ras"`
        Umur        int    `json:"umur"`
    }

    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "status": "error",
            "message": "Data tidak valid",
            "error": err.Error(),
        })
        return
    }

    if input.IDPelanggan != 0 {
        // Cek apakah pelanggan baru ada
        var pelanggan models.Pelanggan
        if err := config.DB.First(&pelanggan, input.IDPelanggan).Error; err != nil {
            c.JSON(http.StatusBadRequest, gin.H{
                "status": "error",
                "message": "Pelanggan tidak ditemukan",
            })
            return
        }
        hewan.IDPelanggan = input.IDPelanggan
    }
    if input.Jenis != "" {
        hewan.Jenis = input.Jenis
    }
    if input.Ras != "" {
        hewan.Ras = input.Ras
    }
    if input.Umur != 0 {
        hewan.Umur = input.Umur
    }

    if err := config.DB.Save(&hewan).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "status": "error",
            "message": "Gagal memperbarui hewan",
            "error": err.Error(),
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "status": "success",
        "message": "Hewan berhasil diperbarui",
        "data": HewanResponse{
            ID:          hewan.ID,
            IDPelanggan: hewan.IDPelanggan,
            Jenis:       hewan.Jenis,
            Ras:         hewan.Ras,
            Umur:        hewan.Umur,
        },
    })
}

func DeleteHewan(c *gin.Context) {
    id := c.Param("id")
    var hewan models.Hewan

    idUint, err := strconv.ParseUint(id, 10, 32)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "status": "error",
            "message": "ID hewan tidak valid",
        })
        return
    }

    if err := config.DB.First(&hewan, "id_hewan = ?", uint(idUint)).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{
            "status": "error",
            "message": "Hewan tidak ditemukan",
        })
        return
    }

    if err := config.DB.Delete(&hewan).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "status": "error",
            "message": "Gagal menghapus hewan",
            "error": err.Error(),
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "status": "success",
        "message": "Hewan berhasil dihapus",
    })
}