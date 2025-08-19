package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	// Buat router Gin
	router := gin.Default()

	// Melayani file statis dari folder "static"
	router.Static("/static", "./static")

	// Muat template HTML dari folder "templates"
	router.LoadHTMLGlob("templates/*.html")

	// Rute untuk halaman utama
	router.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"title": "Selamat Datang di Vextron",
		})
	})

	// Rute untuk halaman "Tentang Kami"
	router.GET("/about", func(c *gin.Context) {
		c.HTML(http.StatusOK, "about.html", gin.H{
			"title": "Tentang Kami",
		})
	})

	// Rute untuk halaman "Produk"
	router.GET("/products", func(c *gin.Context) {
		c.HTML(http.StatusOK, "products.html", gin.H{
			"title": "Produk",
		})
	})

	// Rute untuk halaman "Info Perusahaan"
	router.GET("/info", func(c *gin.Context) {
		c.HTML(http.StatusOK, "info.html", gin.H{
			"title": "Info Perusahaan",
		})
	})

	// Cetak pesan saat server dijalankan
	fmt.Println("Server berjalan di http://localhost:8080")

	// Jalankan server di port 8080
	router.Run(":8080")
}
