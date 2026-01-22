package routes

import (
    "petshop-backend/controllers"
    "petshop-backend/middleware"

    "github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
    api := r.Group("/api")
    {
        // ================= AUTH =================
        api.POST("/login", controllers.Login)

        // ============== PUBLIC DATA ==============
        api.GET("/produk", controllers.GetProduk)
        api.GET("/produk/:id", controllers.GetProdukByID)
        api.GET("/layanan", controllers.GetLayanan)

        // ============ PROTECTED (LOGIN) ============
        protected := api.Group("/")
        protected.Use(middleware.AuthMiddleware())
        {
            // TRANSAKSI
            protected.POST("/transaksi", controllers.CreateTransaksi)
            
            // PELANGGAN - CRUD
            protected.GET("/pelanggan", controllers.GetPelanggan)
            protected.GET("/pelanggan/:id", controllers.GetPelangganByID)
            protected.POST("/pelanggan", controllers.CreatePelanggan)
            protected.PUT("/pelanggan/:id", controllers.UpdatePelanggan)
            protected.DELETE("/pelanggan/:id", controllers.DeletePelanggan)
            
            // HEWAN - CRUD
            protected.GET("/hewan", controllers.GetHewan)
            protected.GET("/hewan/:id", controllers.GetHewanByID)
            protected.POST("/hewan", controllers.CreateHewan)
            protected.PUT("/hewan/:id", controllers.UpdateHewan)
            protected.DELETE("/hewan/:id", controllers.DeleteHewan)

            // ============ ADMIN ONLY ============
            admin := protected.Group("/")
            admin.Use(middleware.AdminOnly())
            {
                // PRODUK - CRUD full
                admin.POST("/produk", controllers.CreateProduk)
                admin.PUT("/produk/:id", controllers.UpdateProduk)
                admin.DELETE("/produk/:id", controllers.DeleteProduk)

                // LAYANAN - CRUD full
                admin.POST("/layanan", controllers.CreateLayanan)
                admin.PUT("/layanan/:id", controllers.UpdateLayanan)
                admin.DELETE("/layanan/:id", controllers.DeleteLayanan)
                
                // LAPORAN - hanya admin
                admin.GET("/laporan/transaksi", controllers.GetLaporanTransaksi)
                
                // USER MANAGEMENT - HAPUS DULU, TAMBAH NANTI
                // admin.GET("/users", controllers.GetUsers)
                // admin.POST("/users", controllers.CreateUser)
                // admin.PUT("/users/:id", controllers.UpdateUser)
                // admin.DELETE("/users/:id", controllers.DeleteUser)
            }
        }
    }
}