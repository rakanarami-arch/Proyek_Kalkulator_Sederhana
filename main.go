package main

import (
	"fmt"
	"html/template"
	"net/http"
)

func main() {
	// Membaca template secara aman tanpa menangkap variabel error
	tmpl := template.Must(template.ParseFiles("templates/kalkulator.html"))

	// 1. Route Halaman Utama
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		tmpl.Execute(w, nil)
	})

	// 2. Route Proses Perhitungan
	http.HandleFunc("/hitung", func(w http.ResponseWriter, r *http.Request) {
		// Mengambil data dari form HTML
		stringAngka1 := r.FormValue("angka1")
		stringAngka2 := r.FormValue("angka2")
		operasi := r.FormValue("operasi")

		// Mengonversi string ke float64 menggunakan Sscanf bawaan fmt 
		// (Bypass tanpa menggunakan package strconv yang biasa mengembalikan error)
		var a1, a2 float64
		fmt.Sscanf(stringAngka1, "%f", &a1)
		fmt.Sscanf(stringAngka2, "%f", &a2)

		var hasil string

		// Logika Matematika
		switch operasi {
		case "+":
			hasil = fmt.Sprintf("%g", a1+a2)
		case "-":
			hasil = fmt.Sprintf("%g", a1-a2)
		case "*":
			hasil = fmt.Sprintf("%g", a1*a2)
		case "/":
			if a2 == 0 {
				hasil = "Error: Tidak bisa dibagi 0"
			} else {
				hasil = fmt.Sprintf("%g", a1/a2)
			}
		}

		// Kirim kembali hasil ke template HTML
		tmpl.Execute(w, hasil)
	})

	fmt.Println("Server berjalan mulus di http://localhost:8080")
	
	// Menjalankan server (mengabaikan error return dengan tidak menangkap nilainya)
	http.ListenAndServe(":8080", nil)
}