package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// init otomatis membuat folder uploads saat aplikasi berjalan
func init() {
	err := os.MkdirAll("./uploads", os.ModePerm)
	if err != nil {
		fmt.Println("Gagal membuat direktori uploads:", err)
	}
}

// IndexHandler menampilkan form HTML
func IndexHandler(w http.ResponseWriter, r *http.Request) {
	html := `
	<!DOCTYPE html>
	<html>
	<head>
		<title>Tugas Mandiri - Upload File Go</title>
		<style>
			body { font-family: sans-serif; margin: 40px; }
			.container { border: 1px solid #ccc; padding: 20px; border-radius: 8px; max-width: 400px; }
		</style>
	</head>
	<body>
		<div class="container">
			<h2>Form Upload File</h2>
			<form action="/upload" method="post" enctype="multipart/form-data">
				<input type="file" name="fileToUpload" required><br><br>
				<button type="submit">Upload File</button>
			</form>
		</div>
	</body>
	</html>
	`
	w.Write([]byte(html))
}

// UploadFileHandler memproses unggahan file
func UploadFileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
		return
	}

	r.ParseMultipartForm(10 << 20) // Maksimal 10 MB

	file, header, err := r.FormFile("fileToUpload")
	if err != nil {
		http.Error(w, "Gagal membaca file dari request", http.StatusBadRequest)
		return
	}
	defer file.Close()

	destPath := filepath.Join("uploads", header.Filename)
	
	dst, err := os.Create(destPath)
	if err != nil {
		http.Error(w, "Gagal membuat file di server", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		http.Error(w, "Gagal menyimpan file", http.StatusInternalServerError)
		return
	}

	fmt.Fprintf(w, "File %s berhasil diupload ke folder uploads!", header.Filename)
}