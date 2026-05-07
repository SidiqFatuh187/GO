package database

import (
	"log"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	// Buat database dulu kalau belum ada
	createDB()

	dsn := "root:@tcp(localhost:3306)/nuvora_db?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal koneksi database: ", err)
	}

	DB = db
	log.Println("✅ Database connected")
}

func createDB() {
	// Koneksi ke MySQL tanpa pilih database dulu
	dsn := "root:@tcp(localhost:3306)/?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal koneksi MySQL: ", err)
	}

	sqlDB, _ := db.DB()
	defer sqlDB.Close()

	_, err = sqlDB.Exec("CREATE DATABASE IF NOT EXISTS nuvora_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;")
	if err != nil {
		log.Fatal("Gagal buat database: ", err)
	}

	log.Println("✅ Database nuvora_db siap")
}