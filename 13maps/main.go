package main

import "fmt"

// ============================================================================
//                           CATATAN LENGKAP MAP DI GOLANG
// ============================================================================
//
// File ini berfungsi sebagai:
// 1) Dokumentasi belajar ulang tentang map di Go
// 2) Referensi praktis ketika lupa cara kerja map
// 3) Contoh implementasi map yang benar dan aman
//
// ============================================================================
//
// ================================
// GAMBARAN UMUM MAP
// ================================
//
// Map adalah struktur data asosiatif:
//   KEY  → VALUE
//
// Berbeda dengan array / slice yang diakses pakai index,
// map diakses menggunakan KEY.
//
// Contoh logika sederhananya:
//   "Alice" → 30
//   "Bob"   → 25
//
// Di memori, map TIDAK menjamin urutan.
// Jangan pernah mengandalkan urutan hasil iterasi map.
//
// ============================================================================
//
// ================================
// SIFAT PENTING MAP
// ================================
//
// 1) KEY HARUS UNIK
//    Jika key sama dimasukkan lagi, value lama diganti.
//
// 2) MAP ADALAH REFERENCE TYPE
//    Jika map disalin ke variabel lain, yang disalin adalah
//    referensi ke data yang sama, bukan salinan datanya.
//
//    Artinya:
//      mapA := map[string]int{"x":1}
//      mapB := mapA
//
//      mapB["x"] = 99
//
//    Maka mapA juga berubah.
//
// 3) MAP TIDAK AMAN UNTUK CONCURRENT WRITE
//    (tidak dibahas di sini, tapi penting untuk backend)
//
// ============================================================================
//
// ================================
// NIL MAP vs EMPTY MAP
// ================================
//
// Nil map:
//    var m map[string]int
//    → m == nil
//    → belum ada alokasi memori
//    → TIDAK BISA digunakan untuk menyimpan data
//
// Empty map:
//    m := map[string]int{}
//    → m != nil
//    → sudah ada alokasi memori
//    → BISA langsung dipakai
//
// Perbedaan ini sangat penting agar tidak panic.
//
// ============================================================================
//
// ================================
// CARA MEMBUAT MAP
// ================================
//
// 1) Dengan make()
//      m := make(map[string]int)
//
//    make() mengalokasikan struktur map di memori
//    sehingga map siap dipakai.
//		Perlu diperhatikan bahwa make pada map tidak memiliki parameter len dan cap terpisah.
// 		Map hanya menerima satu parameter opsional berupa kapasitas awal (initial capacity).
// 		Contoh:
//     		mapMakex = make(map[string]int, 10)
//		Nilai 10 tersebut hanyalah perkiraan kapasitas awal, bukan panjang (len) map.
// 		Len map tetap bernilai 0 hingga elemen benar-benar ditambahkan.
// 		Map juga tidak memungkinkan pengaturan len dan cap secara terpisah;
// 		penggunaan parameter tambahan akan menyebabkan error kompilasi.

//
// 2) Dengan literal kosong
//      m := map[string]int{}
//
//    Sama-sama siap dipakai seperti make().
//
// 3) Dengan data awal
//      m := map[string]int{
//          "Alice": 30,
//          "Bob":   25,
//      }
//
// ============================================================================
//
// ================================
// AKSES & PENGECEKAN KEY
// ================================
//
// Akses biasa:
//    age := m["Alice"]
//
// Jika key tidak ada → age berisi ZERO VALUE dari tipe value.
//
// Oleh karena itu gunakan idiom penting:
//    value, ok := m[key]
//
// ok == true  → key ada
// ok == false → key tidak ada
//
// Ini wajib dipakai untuk kode yang aman.
//
// ============================================================================
//
// ================================
// OPERASI MAP
// ================================
//
// Menambah / mengubah data:
//    m[key] = value
//
// Menghapus data:
//    delete(m, key)
//
// Menghitung jumlah data:
//    len(m)
//
// Iterasi:
//    for key, value := range m { ... }
//
// Untuk cek key ada tidaknya
// value, ok = m[key]
//
// ============================================================================
//
// ================================
// ATURAN TIPE KEY & VALUE
// ================================
//
// KEY HARUS COMPARABLE:
//    string, int, bool, pointer,
//    array (jika elemennya comparable),
//    struct (jika semua field comparable)
//
// KEY TIDAK BOLEH:
//    slice, map, function
//
// VALUE BOLEH APA SAJA:
//    int, string, struct, slice, map, dll.
//
// ============================================================================
//
// ================================
// KENAPA MAP PENTING DI BACKEND?
// ================================
//
// - Menyimpan cache
// - Menyimpan konfigurasi
// - Parsing JSON
// - Lookup cepat
// - Implementasi session, token, dll.
//
// ============================================================================
//
// Setelah memahami komentar ini,
// kamu bisa membaca func main() baris demi baris
// dan akan langsung paham maksud setiap operasi.
//
// ============================================================================

func main() {

	// =========================
	// 1. NIL MAP
	// =========================
	// Deklarasi map tanpa inisialisasi
	// Artinya: belum ada alokasi memori sama sekali
	// mapNil sekarang bernilai nil
	var mapNil map[string]int
	fmt.Println("check sama dengan nil:", mapNil == nil)

	// Mencetak nil map → output: map[]
	// Walaupun terlihat seperti map kosong, ini sebenarnya NIL MAP
	fmt.Println("mapNil:", mapNil)

	// =========================
	// 2. EMPTY MAP (LITERAL)
	// =========================
	// Membuat map kosong dengan literal
	// Bedanya dengan nil map:
	// → sudah ada alokasi memori
	// → sudah bisa langsung digunakan untuk menyimpan data
	mapEmpty := map[string]int{}

	fmt.Println("mapEmpty before adding data:", mapEmpty)

	// Menambahkan pasangan key-value ke dalam map
	// Key: "satu", Value: 1
	mapEmpty["satu"] = 1

	// Sekarang mapEmpty berisi 1 data
	fmt.Println("mapEmpty after adding data:", mapEmpty)

	// =========================
	// 3. MAP DENGAN make()
	// =========================
	// make() juga membuat map siap pakai
	// Ini cara paling umum dan aman
	mapMake := make(map[string]int)

	// Menyimpan data ke dalam mapMake
	mapMake["dua"] = 2

	fmt.Println("mapMake after adding data:", mapMake)

	// =========================
	// 4. MAP DENGAN DATA AWAL
	// =========================
	// Membuat map langsung dengan isi awal
	// Setiap key harus unik
	nameAgeMap := map[string]int{
		"Alice": 30,
		"Bob":   25,
	}

	// len(map) → jumlah pasangan key-value
	fmt.Println("nameAgeMap:", nameAgeMap, "memiliki panjang:", len(nameAgeMap))

	// =========================
	// 5. MEMBACA DATA MAP DENGAN CEK KEY
	// =========================
	// Mengambil value dari key "Alice"
	// Menggunakan idiom: value, ok := map[key]
	// ok == true  → key ditemukan
	// ok == false → key tidak ditemukan
	ageOfAlice, ok := nameAgeMap["Alice"]

	if ok {
		// Jika key ada, cetak value
		fmt.Println("Age of Alice:", ageOfAlice)
	} else {
		// Jika key tidak ada
		fmt.Println("Alice not found in map")
	}

	// =========================
	// 6. ITERASI MAP
	// =========================
	// for-range membaca seluruh pasangan key-value
	// Urutan tidak dijamin sama setiap program dijalankan
	for name, age := range nameAgeMap {
		fmt.Printf("Name: %s, Age: %d\n", name, age)
	}

	// =========================
	// 7. VALUE MAP TIDAK HARUS COMPARABLE
	// =========================
	// Map ini menggunakan slice sebagai value
	// Ini legal karena aturan "comparable" hanya berlaku untuk KEY
	mapWithSliceValue := make(map[string][]int)

	// Menyimpan slice sebagai value
	mapWithSliceValue["primes"] = []int{2, 3, 5, 7, 11}

	fmt.Println("mapWithSliceValue:", mapWithSliceValue)

	// penerapan value, ok := nameMap[key] untuk check key ada tidaknya
	_, existKey := nameAgeMap["Alice"]
	if existKey{
		delete(nameAgeMap, "Alice")
	}
	fmt.Println("final nameAgeMap", nameAgeMap)
}

