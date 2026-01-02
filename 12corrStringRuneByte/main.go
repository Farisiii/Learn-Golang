package main

import (
	"fmt"
	"strings"
)

// ============================================================================
//                       CATATAN LENGKAP STRING DI GOLANG
// ============================================================================
//
// STRING DI GO:
// - Disimpan sebagai urutan BYTE (UTF-8 encoded)
// - IMMUTABLE → tidak bisa diubah langsung
// - Unicode character dapat menggunakan 1–4 byte
//
// Konsekuensi besar:
// 1. len(string) menghitung BYTE, bukan karakter
// 2. string[index] mengembalikan BYTE
// 3. Untuk karakter Unicode → gunakan RUNE
// 4. Setiap perubahan string = alokasi memori baru
//
// ============================================================================
//
// ================================
// 1. UTF-8 & PERHITUNGAN BYTE
// ================================
//
// Contoh: "Halo😊"
//
// 'H'  → 1 byte
// 'a'  → 1 byte
// 'l'  → 1 byte
// 'o'  → 1 byte
// '😊' → 4 byte
//
// Total byte = 8
// len("Halo😊") = 8, bukan 5
//
// ============================================================================
//
// ================================
// 2. STRING BERSIFAT IMMUTABLE
// ================================
//
// Artinya:
// - Data string tidak bisa diubah setelah dibuat
// - Operasi seperti s += "A" selalu membuat string BARU
// - String lama tetap ada sampai garbage collector membersihkan
//
// Contoh SALAH:
//   str[0] = 'h'   ❌ compile error
//
// Cara BENAR:
//   → konversi ke []rune atau []byte
//   → ubah isinya
//   → konversi kembali ke string
//
// ============================================================================
//
// ================================
// 3. MENGAPA strings.Builder?
// ================================
//
// Jika kita melakukan:
//
//   s := ""
//   for i := 0; i < 1000; i++ {
//       s += "A"
//   }
//
// Maka setiap iterasi:
// - Alokasi string baru
// - Salin seluruh data lama
// - Buang string lama
//
// Kompleksitas waktu ≈ O(n²)
// BOROS memori dan sangat lambat
//
// strings.Builder:
// - Menyediakan buffer internal yang dapat tumbuh
// - Menyimpan hasil tanpa membuat string baru tiap iterasi
// - Jauh lebih efisien untuk concatenation besar
//
// builder.Grow(n):
// - Memesan kapasitas awal buffer
// - Menghindari banyak realokasi
// - Meningkatkan performa signifikan
//
// ============================================================================
//
// ================================
// 4. BAHAYA SLICE STRING
// ================================
//
// String slice bekerja berdasarkan BYTE, bukan karakter.
// Memotong string Unicode di tengah byte dapat merusak karakter.
//
// ============================================================================

func main() {

	// ==========================================================
	// Contoh string ASCII + Unicode
	// ==========================================================

	str := "Halo,sayaGopher!😊😊"

	// len() menghitung jumlah BYTE
	fmt.Println("len(str) (byte):", len(str))

	// Mengakses index string → hasilnya BYTE
	fmt.Println("byte pertama:", str[0])
	fmt.Println("byte terakhir:", str[len(str)-1])

	// Konversi byte ke string agar terlihat karakternya
	fmt.Println("karakter pertama:", string(str[0]))

	// ==========================================================
	// Akses karakter yang BENAR menggunakan RUNE
	// ==========================================================

	// Konversi string → []rune
	// Setiap rune = satu karakter Unicode
	runes := []rune(str)

	fmt.Println("jumlah karakter (rune):", len(runes))
	fmt.Println("karakter pertama:", string(runes[0]))
	fmt.Println("karakter terakhir:", string(runes[len(runes)-1]))

	// ==========================================================
	// for-range membaca UTF-8 dengan benar
	// ==========================================================

	for index, char := range str {
		// index = posisi BYTE
		// char  = karakter Unicode
		fmt.Printf("byte index %d → karakter %c\n", index, char)
	}

	// ==========================================================
	// Modifikasi string (cara yang BENAR)
	// ==========================================================

	// Karena string immutable → ubah melalui rune
	runes[0] = 'h'
	runes[1] = 'a'

	// Konversi kembali ke string
	str = string(runes)
	fmt.Println("string setelah diubah:", str)

	// ==========================================================
	// Penggabungan string: cara BURUK vs cara BENAR
	// ==========================================================

	// ❌ Cara BURUK → alokasi ulang setiap iterasi
	buruk := ""
	for i := 0; i < 100; i++ {
		buruk += "A"
	}
	fmt.Println("hasil buruk:", buruk)

	// ✅ Cara BENAR → strings.Builder
	var builder strings.Builder

	// Pesan kapasitas awal → mencegah realokasi berulang
	builder.Grow(100)

	for i := 0; i < 100; i++ {
		builder.WriteString("A")
	}

	hasil := builder.String()
	fmt.Println("hasil builder:", hasil)

	// ==========================================================
	// Slice string & konversi ke byte
	// ==========================================================

	// Memotong berdasarkan BYTE
	sliceStr := hasil[3:30]
	fmt.Println("sliceStr:", sliceStr)

	// Konversi string → []byte
	bytes := []byte(sliceStr)
	fmt.Println("byte slice:", bytes)
}
