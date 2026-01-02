package main

import "fmt"

// ============================================================================
//                         CATATAN LENGKAP ARRAY DI GOLANG
// ============================================================================
//
// 1. KONSEP DASAR ARRAY
// --------------------
// Array adalah struktur data yang:
// - Menyimpan sekumpulan nilai dengan *tipe yang sama*
// - Memiliki *ukuran tetap* (fixed size) sejak dideklarasikan
//
// Contoh:
//   [5]int  → array berisi 5 elemen bertipe int
//
// Hal penting:
// - Tipe array di Go mencakup *ukuran dan tipe*
//   → [5]int dan [6]int adalah *dua tipe berbeda*
// - Ukuran array harus berupa konstanta (bukan variabel)
//
// Contoh SALAH:
//     var n int = 5
//     var arr [n]int   // ❌ tidak boleh, ukuran harus konstan
//
// ---------------------------------------------------------------------------
//
// 2. AKSES ELEMEN ARRAY
// --------------------
// Elemen array diakses menggunakan index
// Index dimulai dari 0
//
// ---------------------------------------------------------------------------
//
// 3. PANJANG ARRAY
// ----------------
// len(array) → jumlah elemen array
//
// ---------------------------------------------------------------------------
//
// 4. ARRAY MULTIDIMENSI
// --------------------
// Go mendukung array 2D, 3D, dst.
// Setiap dimensi harus memiliki ukuran tetap
//
// Contoh matriks 2x3:
//     var m [2][3]int
//
// ============================================================================

func main() {

	// =========================================================
	// ARRAY DENGAN UKURAN TETAP
	// =========================================================

	// Membuat array dengan ukuran 5 dan langsung diisi
	var n = [5]int{1, 2, 3, 4, 5}

	// Menampilkan seluruh isi array
	fmt.Println("Array n:", n)

	// Akses elemen menggunakan index
	// Ingat: index dimulai dari 0
	fmt.Println("Elemen pertama:", n[0]) // 1
	fmt.Println("Elemen kedua:", n[1])   // 2

	// Menampilkan panjang array
	// len() tidak mengembalikan index terakhir,
	// tapi jumlah total elemen
	fmt.Println("Panjang array n:", len(n))

	// =========================================================
	// ARRAY DENGAN UKURAN OTOMATIS
	// =========================================================

	// Tanda [...] menyuruh Go menghitung jumlah elemen secara otomatis
	// Ini berguna supaya kita tidak perlu menghitung manual ukurannya
	var n2 = [...]int{10, 20, 30}

	fmt.Println("\nArray n2:", n2)
	fmt.Println("Elemen pertama n2:", n2[0])
	fmt.Println("Elemen kedua n2:", n2[1])
	fmt.Println("Panjang array n2:", len(n2))

	// Kelebihan:
	// - Lebih aman
	// - Tidak rawan salah hitung ukuran

	// =========================================================
	// ARRAY MULTIDIMENSI (MATRIKS)
	// =========================================================

	// Membuat array 2 dimensi:
	// 2 baris, masing-masing 3 kolom
	var matriksku [2][3]int = [2][3]int{
		{1, 2, 3}, // baris ke-1
		{4, 5, 6}, // baris ke-2
	}

	fmt.Println("\nMatriks 2x3:")
	fmt.Println(matriksku)

	// Mengakses elemen:
	// [baris][kolom]
	fmt.Println("Elemen baris 1 kolom 2:", matriksku[0][1])

	// Penjelasan:
	// matriksku[0]    → baris pertama → {1, 2, 3}
	// matriksku[0][1] → elemen kedua dari baris pertama → 2
}
