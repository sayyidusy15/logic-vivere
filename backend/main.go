package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

//tabel "news" di database MySQL
type News struct {
	ID             uint   `json:"id" gorm:"primaryKey"`
	JudulBerita    string `json:"judul_berita"`
	TanggalRelease string `json:"tanggal_release"`
	Category       string `json:"category"`
	Status         string `json:"status"`
}

func main() {
	// koneksi ke database MySQL
	dsn := "root:root123@tcp(127.0.0.1:3306)/vivere_db?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("gagal terhubung ke database:", err)
	}
	fmt.Println("berhasil terhubung")
	
	// buat tabel "news" di mysql 
	db.AutoMigrate(&News{})

	// router Gin
	r := gin.Default()

	// CORS sederhana supaya Vue (port 5173) diizinkan akses Go (port 8081)
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	//Route tes awal
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Server Go jalan!",
		})
	})

	// READ: Ambil semua data berita
	r.GET("/news", func(c *gin.Context) {
		var listNews []News
		db.Order("id desc").Find(&listNews)
		c.JSON(200, listNews)
	})

	// Create
	r.POST("/news", func(c *gin.Context){
		var input News
		// read json 
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		// Simpan ke database MySQL
		db.Create(&input)
		c.JSON(200, input)
	})

	// Update editt data berita berdasarkan ID
	r.PUT("/news/:id", func(c *gin.Context) {
		id := c.Param("id")
		var news News

		// Cari dulu datanya di MySQL berdasarkan ID
		if err := db.First(&news, id).Error; err != nil {
			c.JSON(404, gin.H{"error": "Data tidak ditemukan"})
			return
		}

		// Baca data perubahan dari request JSON
		var input News
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		// Timpa field lama dengan field baru
		news.JudulBerita = input.JudulBerita
		news.TanggalRelease = input.TanggalRelease
		news.Category = input.Category
		news.Status = input.Status

		// Simpan perubahan ke database
		db.Save(&news)
		c.JSON(200, news)
	})

	// 4. DELETE: Hapus data berita berdasarkan ID
	r.DELETE("/news/:id", func(c *gin.Context) {
		id := c.Param("id")
		db.Delete(&News{}, id)
		c.JSON(200, gin.H{"message": "Data berhasil dihapus"})
	})


	// jalanin server. 8080 sedang dipake container lain
	r.Run(":8081")
}