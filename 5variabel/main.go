package main

import "fmt"

// ============================================================================
//                        CATATAN VARIABEL DI GOLANG
// ============================================================================
//
// 1. DEKLARASI VARIABEL DALAM SATU BARIS
// -----------------------------------
// Di Go, kita bisa mendeklarasikan **beberapa variabel sekaligus** dalam
// satu baris, baik dengan `var` maupun dengan short declaration `:=`.
//
// Contoh dengan `var`:
//     var namaDepan string, umur int = "John", 25
//
// Contoh dengan short declaration:
//     nama, umur := "Doe", 30
//
// ---------------------------------------------------------------------------
//
// 2. TIPE DATA BISA DITENTUKAN ATAU DISIMPULKAN
// --------------------------------------------
// a. Dengan tipe eksplisit:
//        var umur int = 25
//
// b. Tanpa tipe eksplisit (type inference):
//        var berat = 70.5
//
// c. Short declaration (selalu inferensi tipe):
//        beratmu := 71.0
//
// ---------------------------------------------------------------------------
//
// 3. ATURAN PENTING
// ----------------
// - `:=` hanya boleh digunakan **di dalam function**
// - `var` bisa digunakan di luar dan di dalam function
// - Jumlah variabel harus sesuai dengan jumlah nilai yang diberikan
//
// ============================================================================

func main() {

	// --------------------------------------------
	// Deklarasi beberapa variabel sekaligus
	// --------------------------------------------

	// Dua variabel string dalam satu baris
	var namaDepan, namaBelakang string = "John", "Doe"

	// Dua variabel int dalam satu baris
	var umur, tinggi int = 25, 175

	// Variabel dengan tipe disimpulkan otomatis (float64)
	var berat = 70.5

	// Short declaration → otomatis membuat variabel baru bertipe float64
	beratmu := 71.0

	// --------------------------------------------
	// Menampilkan hasil
	// --------------------------------------------
	fmt.Println("Beratmu:", beratmu)
	fmt.Println("Nama:", namaDepan, namaBelakang)
	fmt.Println("Umur:", umur, "Tinggi:", tinggi, "Berat:", berat)
}
