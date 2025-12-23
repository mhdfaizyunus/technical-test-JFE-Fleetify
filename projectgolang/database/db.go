package database

import (
	"fmt"
	"log"
	"projectgolang/models" 
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	dsn := "root:@tcp(127.0.0.1:3306)/pos_db?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatal("Koneksi gagal: ", err)
	}

	db.AutoMigrate(&models.User{}, &models.Supplier{}, &models.Item{}, &models.Purchasing{}, &models.PurchasingDetail{})
	DB = db
	fmt.Println("Database Terkoneksi!")
}