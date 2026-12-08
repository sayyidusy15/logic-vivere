package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	// koneksi ke database MySQL
	dsn := "root:root123@tcp(127.0.0.1:3306)/vivere_db?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("gagal terhubung ke database:", err)
	}
	fmt.Println("berhasil terhubung")
	_ = db

	// router Gin
	r := gin.Default()

	//Route tes awal
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Server Go jalan!",
		})
	})

	//jalanin server. 8080 sedang dipake container lain
	r.Run(":8081")
}