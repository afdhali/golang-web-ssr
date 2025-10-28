package config

import (
	"database/sql"
	"time"

	// Import MySQL driver
	_ "github.com/go-sql-driver/mysql"
)

// GetDatabase membuat dan mengembalikan database connection
// Function ini menggunakan connection pooling untuk performa optimal
func GetDatabase() *sql.DB {
	// DSN (Data Source Name) untuk koneksi MySQL
	dsn := "root:root123@tcp(localhost:3306)/belajar-golang-db?parseTime=true&loc=Asia%2FJakarta"
	
	// Buka koneksi database
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		panic(err)
	}

	// Setup connection pooling
	db.SetMaxIdleConns(10)        // Koneksi idle yang disimpan
	db.SetMaxOpenConns(100)       // Maximum koneksi yang bisa dibuka
	db.SetConnMaxLifetime(60 * time.Minute)  // Lifetime koneksi
	db.SetConnMaxIdleTime(10 * time.Minute)  // Idle time sebelum ditutup

	// Test koneksi
	err = db.Ping()
	if err != nil {
		panic(err)
	}

	return db
}

// CloseDatabase menutup database connection
// PENTING: Selalu close database setelah selesai digunakan
func CloseDatabase(db *sql.DB) {
	err := db.Close()
	if err != nil {
		panic(err)
	}
}