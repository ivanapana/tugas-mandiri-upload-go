package main

import (
	"TugasMandiri2/routes"
	"fmt"

	"github.com/joho/godotenv"
)

// @title Tugas Mandiri 2 - Upload File
// @version 1.0
// @description Program handler untuk mengupload file menggunakan Go
func main() {
	// Memuat file .env (jika ada)
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Info: File .env tidak ditemukan, mengabaikan...")
	}
	
	// Memanggil routes
	routes.RegisterRoutes()
}