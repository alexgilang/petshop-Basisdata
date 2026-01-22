package main

import (
	"fmt"
	"petshop-backend/config"
	"petshop-backend/models"
	"petshop-backend/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// Tambahkan logging middleware
	r.Use(func(c *gin.Context) {
		fmt.Printf("[%s] %s %s\n", c.Request.Method, c.Request.URL.Path, c.ClientIP())
		c.Next()
	})

	// CORS middleware
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// Connect to database
	config.ConnectDB()
	fmt.Println("Database connected successfully")

	// Auto migrate tables
	db := config.DB
	db.AutoMigrate(
		&models.User{},
		&models.Pelanggan{},
		&models.Hewan{},
		&models.Produk{},
		&models.Layanan{},
		&models.Transaksi{},
		&models.DetailTransaksiProduk{},
		&models.DetailTransaksiLayanan{},
		&models.Kasir{},
		&models.Histori{},
		&models.LaporanTransaksi{},
	)
	fmt.Println("Database migrated successfully")

	// Setup routes
	routes.SetupRoutes(r)

	// Print available routes
	fmt.Println("\nAvailable Routes:")
	for _, route := range r.Routes() {
		fmt.Printf("%-6s %s\n", route.Method, route.Path)
	}
	fmt.Println("\nServer running on http://localhost:8080")

	r.Run(":8080")
}
