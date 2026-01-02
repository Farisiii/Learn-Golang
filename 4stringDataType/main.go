package main

import "fmt"

// ============================================================================
//                      CATATAN STRING, UNICODE, DAN RUNE DI GOLANG
// ============================================================================
//
// • String di Go **mendukung Unicode**, jadi bisa menyimpan karakter dari
//   berbagai bahasa di dunia.
//
// • String di Go disimpan dalam encoding **UTF-8**.
//   - Karakter ASCII  : 1 byte  (contoh: 'A', 'B', '1')
//   - Karakter non-ASCII: 2–4 byte (contoh: '世', '界')
//
// • String di Go adalah **immutable**
//   → Setelah dibuat, isinya **tidak bisa diubah langsung**
//   → Yang bisa dilakukan hanyalah membuat **string baru**
//
// • String di Go adalah **kumpulan byte**
//   → indexing string menggunakan `[i]` akan menghasilkan **byte**, bukan karakter
//
// • `rune` adalah alias dari `int32`
// sedangkan kalau byte itu ya uint8 PERHATIKAN
//   → digunakan untuk menyimpan **1 karakter Unicode**
//
// ============================================================================

func main() {

	// ----------------------------------------------------------------
	// STRING BIASA + IMMUTABLE
	// ----------------------------------------------------------------

	var myString string = "Hello, 世界"
	fmt.Println("myString:", myString)

	// String tidak bisa diubah isinya langsung,
	// tapi kita bisa membuat string baru
	myString = "Halo, Dunia"
	fmt.Println("myString setelah diubah:", myString)

	// ----------------------------------------------------------------
	// AKSES STRING DENGAN INDEX → HASILNYA BYTE
	// ----------------------------------------------------------------

	var stringku string = "世 ada kah kopi"

	// Mengakses elemen pertama dengan indexing
	// Hasilnya adalah BYTE, bukan karakter
	fmt.Println("stringku[0] dalam bentuk byte:", stringku[0])
	fmt.Println("stringku[0] jika dikonversi ke string:", string(stringku[0]))

	// Kenapa salah?
	// Karena karakter '世' disimpan dalam **3 byte** di UTF-8,
	// jadi stringku[0] hanya mengambil byte pertamanya saja.

	// ----------------------------------------------------------------
	// AKSES KARAKTER DENGAN RUNE
	// ----------------------------------------------------------------

	// Konversi string menjadi slice of rune
	stringRune := []rune(stringku)

	// Sekarang setiap index merepresentasikan 1 karakter Unicode
	fmt.Println("stringRune[0] dalam bentuk rune:", stringRune[0])
	fmt.Println("stringRune[0] jika dikonversi ke string:", string(stringRune[0]))

	// ----------------------------------------------------------------
	// PERBEDAAN PANJANG STRING DAN RUNE
	// ----------------------------------------------------------------

	fmt.Println("Panjang string (byte):", len(stringku))
	fmt.Println("Panjang rune (karakter):", len(stringRune))
}
