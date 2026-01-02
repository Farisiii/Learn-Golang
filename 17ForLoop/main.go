package main

import "fmt"

// ============================================================================
//                         CATATAN LENGKAP FOR LOOP DI GOLANG
// ============================================================================
//
// Golang hanya punya satu keyword perulangan: `for`
// Tapi `for` di Go bisa menggantikan:
// - while
// - do while
// - foreach
//
// ============================================================================

var a = []int{1, 2, 3, 4, 5, 6}
var b string = "doni"
var names = []string{"salma", "Widat", "doni", "tuman"}
var c int = 0

func main() {

	// =====================================================================
	// FOR LOOP DENGAN RANGE
	// =====================================================================
	// Bentuk:
	// for index, value := range collection { }
	//
	// - index  → posisi elemen
	// - value  → isi elemen
	// - Jika salah satu tidak dipakai, gunakan `_`
	//
	// Range cocok untuk:
	// - slice
	// - array
	// - string (rune per karakter)
	// - map
	// - channel

	for _, name := range names {

		// Selama name bukan "doni", tampilkan nama
		if name != b {
			fmt.Printf("nama kamu adalah %v\n", name)
		} else {
			// Begitu ketemu "doni", loop dihentikan total
			break
		}
	}

	// =====================================================================
	// FOR LOOP DENGAN KONDISI (mirip while)
	// =====================================================================
	// Bentuk:
	// for condition { }
	//
	// Loop berjalan selama condition bernilai true
	// Cocok untuk loop yang jumlah iterasinya tidak pasti

	outer: // label digunakan untuk mengontrol loop bersarang
	for c < 5 {

		// Cetak nilai c
		fmt.Println(c)

		// Update c agar loop tidak infinite
		c++

		// Ketika c mencapai 3, masuk ke loop kedua
		if c == 3 {

			// Loop di dalam loop
			for _, name := range names {
				fmt.Println(name)

				// Jika menemukan "doni",
				// hentikan loop paling luar (outer)
				if name == b {
					break outer
				}
			}
		}
	}

	// =====================================================================
	// FOR LOOP DENGAN CLAUSE KLASIK
	// =====================================================================
	// Bentuk:
	// for init; condition; post { }
	//
	// init      → dijalankan sekali di awal
	// condition → dicek setiap iterasi
	// post      → dijalankan setelah tiap iterasi

	for i := 0; i < 10; i += 2 {

		// i bertambah 2 setiap iterasi
		// Output: 0 2 4 6 8
		fmt.Println(i)
	}

	// =====================================================================
	// RINGKASAN MENTAL MODEL
	// =====================================================================
	//
	// - Range → untuk koleksi
	// - Condition → untuk loop tidak pasti
	// - Clause → untuk loop terkontrol klasik
	//
	// - break    → keluar dari loop
	// - continue → lompat ke iterasi berikutnya
	// - label    → mengontrol loop bersarang
}
