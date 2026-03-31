package routes

import (
	"TugasMandiri2/handlers"
	"fmt"
	"net/http"
)

func RegisterRoutes() {
	// Rute untuk form HTML dan proses upload
	http.HandleFunc("/", handlers.IndexHandler)
	http.HandleFunc("/upload", handlers.UploadFileHandler)

	// Menjalankan server
	fmt.Println("Server berjalan di port http://localhost:9000")
	err := http.ListenAndServe(":9000", nil)
	if err != nil {
		fmt.Println("Server gagal berjalan:", err)
	}
}