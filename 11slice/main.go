package main

import "fmt"

// ============================================================================
//                        CATATAN LENGKAP SLICE DI GOLANG
// ============================================================================
//
// SLICE BUKANLAH ARRAY.
// Slice adalah struktur kecil yang berisi 3 komponen:
//
//   pointer → menunjuk ke array di memori
//   length  → jumlah elemen aktif
//   capacity→ jumlah elemen maksimal sebelum alokasi ulang
//
// Struktur internal slice:
//
//   type slice struct {
//       ptr *T
//       len int
//       cap int
//   }
//
// Inilah sebabnya slice bersifat *reference* ke array.
//
// ============================================================================
//
// 1. KONSEP DASAR SLICE
// -------------------
// - Ukuran fleksibel (tidak seperti array)
// - Mengacu ke array yang sama sampai capacity terlampaui
// - Perubahan pada slice dapat mempengaruhi array dan slice lain
//
// ============================================================================
//
// 2. LENGTH & CAPACITY
// -------------------
// len(slice) → elemen aktif
// cap(slice) → ruang maksimal sebelum alokasi array baru
//
// Jika append > capacity:
// → Go membuat array baru
// → menyalin seluruh isi lama
// → slice kini menunjuk ke array baru
//
// ============================================================================
//
// 3. SLICE DARI ARRAY
// ------------------
// Bentuk:
//   [start:end] → start sampai end-1
//   [start:]    → start sampai akhir
//   [:end]      → awal sampai end-1
//   [:]         → seluruh array
//
// Selama append belum melebihi capacity:
// → array asli ikut berubah
//
// ============================================================================
//
// 4. NIL SLICE vs EMPTY SLICE
// --------------------------
// nil slice   → belum dialokasikan → nil
// empty slice → sudah dialokasikan → []
//
// Keduanya:
//   len = 0
//   sama-sama bisa append
//
// Perbedaannya ada di memori & perbandingan dengan nil.
//
// ============================================================================
//
// 5. BAHAYA REFERENCE SLICE
// ------------------------
// Banyak slice bisa menunjuk ke array yang sama.
// Append kecil bisa diam-diam mengubah data di tempat lain.
//
// ============================================================================
//
// 6. PEMECAHAN SLICE & COPY
// ------------------------
// append(dst, src...) → buat slice baru tanpa reference lama
// copy(dest, src)     → salin data sesuai panjang dest
//
// ============================================================================

func main() {

	// =========================================================
	// ARRAY (FIXED SIZE)
	// =========================================================
	arr := [7]int{1, 2, 3, 4, 5, 6, 7}

	fmt.Println("array:", arr)
	fmt.Println("len:", len(arr))
	fmt.Println("cap:", cap(arr))

	// =========================================================
	// SLICE DARI ARRAY
	// =========================================================
	slice := arr[3:5] // elemen ke-3 dan ke-4

	// slice menunjuk ke elemen arr[3]
	// capacity = dari index 3 sampai akhir array
	fmt.Println("\nslice:", slice)
	fmt.Println("len slice:", len(slice))
	fmt.Println("cap slice:", cap(slice))

	// =========================================================
	// NIL & EMPTY SLICE
	// =========================================================
	var sNil []int          // belum ada alokasi memori
	sEmpty := []int{}      // sudah ada slice header, array kecil dialokasikan

	fmt.Println("\nnil slice:", sNil, len(sNil), cap(sNil))
	fmt.Println("empty slice:", sEmpty, len(sEmpty), cap(sEmpty))

	// =========================================================
	// SLICE LITERAL DENGAN INDEX
	// =========================================================
	// index ke-4 diisi 8, sisanya otomatis 0
	s := []int{2, 1, 3, 4: 8}

	fmt.Println("\ns:", s)
	fmt.Println("len:", len(s))
	fmt.Println("cap:", cap(s))

	// =========================================================
	// MAKE
	// =========================================================
	// length = 5, capacity = 10
	m := make([]int, 5, 10)

	fmt.Println("\nm:", m)
	fmt.Println("len:", len(m))
	fmt.Println("cap:", cap(m))

	// =========================================================
	// EFEK CAPACITY TERHADAP ARRAY ASLI
	// =========================================================
	base := [5]int{10, 20, 30, 40, 50}
	view := base[1:3] // menunjuk ke elemen 20

	fmt.Println("\nsebelum append")
	fmt.Println("base:", base)
	fmt.Println("view:", view)

	// masih muat → ubah array asli
	view = append(view, 99)

	fmt.Println("\nappend kecil (masih satu array)")
	fmt.Println("base:", base)
	fmt.Println("view:", view)

	// melewati capacity → array baru dibuat
	view = append(view, 100, 101)

	fmt.Println("\nappend besar (array baru)")
	fmt.Println("base:", base)
	fmt.Println("view:", view)

	// =========================================================
	// MEMUTUS RELASI DENGAN ARRAY ASLI
	// =========================================================
	source := [10]int{1,2,3,4,5,6,7,8,9,10}

	clone := append([]int{}, source[2:5]...)

	clone = append(clone, 99, 100)

	fmt.Println("\nclone:", clone)
	fmt.Println("source:", source)

	// =========================================================
	// COPY
	// =========================================================
	src := []int{1, 2, 3, 4, 5}
	dst := make([]int, 3)

	n := copy(dst, src)

	fmt.Println("\ndst:", dst)
	fmt.Println("copied:", n)

	// =========================================================
	// NIL SLICE LANGSUNG APPEND
	// =========================================================
	var z []int
	z = append(z, 1, 2, 3)

	fmt.Println("\nz:", z)
}
