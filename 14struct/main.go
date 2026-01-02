package main

import "fmt"

// ============================================================================
//                      CATATAN LENGKAP STRUCT DI GOLANG
// ============================================================================
//
// Struct digunakan untuk membentuk **tipe data baru** yang berisi beberapa field.
// Struct merupakan fondasi utama dalam pemodelan data pada backend development.
//
// ============================================================================
//
// 1. KONSEP DASAR
// ---------------------------------------------------------------------------
// Struct adalah kumpulan beberapa field dengan tipe data berbeda
// yang digabungkan menjadi satu entitas.
//
// Contoh dunia nyata:
//   Person  → name, age, isMarried
//   Product → id, name, price, stock
//
// Dengan struct, program menjadi:
// - lebih terstruktur
// - lebih mudah dipahami
// - lebih mudah dikembangkan dan dirawat
//
// ============================================================================
//
// 2. DEFINISI STRUCT
// ---------------------------------------------------------------------------
// Bentuk umum deklarasi struct:
//
//   type NamaStruct struct {
//       field1 tipeData
//       field2 tipeData
//   }
//
// Struct berperan sebagai *blueprint* atau cetakan data.
//
// Aturan penamaan:
// - Gunakan huruf awal **kapital** jika struct ingin diakses dari package lain (exported).
// - Gunakan huruf awal **kecil** jika struct hanya digunakan di dalam package (unexported).
// - Aturan yang sama berlaku untuk field di dalam struct:
//   * Kapital → dapat diakses dari luar package
//   * Kecil   → hanya untuk internal package
//
// ============================================================================
//
// 3. ZERO VALUE STRUCT
// ---------------------------------------------------------------------------
// Jika struct dibuat tanpa inisialisasi field:
//
//   var p Person
//
// Maka semua field otomatis berisi zero value:
//   string  → ""
//   int     → 0
//   bool    → false
//   pointer → nil
//
// ============================================================================
//
// 4. MUTABILITY
// ---------------------------------------------------------------------------
// Struct bersifat **mutable**, artinya nilai field dapat diubah
// setelah struct dibuat.
//
// ============================================================================
//
// 5. FORMAT OUTPUT
// ---------------------------------------------------------------------------
// Beberapa format saat mencetak struct:
//   %v  → menampilkan nilai field saja
//   %+v → menampilkan nilai field beserta nama field
//
// ============================================================================
//
// 6. ANONYMOUS STRUCT
// ---------------------------------------------------------------------------
// Anonymous struct adalah struct tanpa nama tipe.
// Biasanya digunakan untuk kebutuhan data sementara atau lokal.
//
// ============================================================================

// =========================
// Definisi tipe struct Person
// =========================
type Person struct {
	name      string   // nama seseorang
	age       int      // umur
	isMarried bool     // status pernikahan
}

func main() {

	// ============================================================
	// 1. STRUCT LITERAL (POSITIONAL)
	// ============================================================
	// Mengisi struct berdasarkan urutan field yang didefinisikan
	// Urutan WAJIB sama dengan definisi struct
	// Person{name, age, isMarried}
	var person1 = Person{"Dani", 22, true}

	// Menampilkan struct
	fmt.Println("person1:", person1)


	// ============================================================
	// 2. STRUCT LITERAL (NAMED FIELD)
	// ============================================================
	// Mengisi struct menggunakan nama field
	// Urutan tidak penting
	var person2 = Person{
		name:      "Dina",
		age:       25,
		isMarried: true,
	}

	fmt.Println("person2:", person2)


	// ============================================================
	// 3. AKSES FIELD STRUCT
	// ============================================================
	// Menggunakan dot notation
	fmt.Println("Nama person1:", person1.name)
	fmt.Println("Umur person2:", person2.age)


	// ============================================================
	// 4. FORMAT OUTPUT STRUCT
	// ============================================================
	// %v  → hanya nilai
	// %+v → nama field + nilai
	fmt.Printf("person1 menggunakan %%v: %v\n", person1)
	fmt.Printf("person2 menggunakan %%+v: %+v\n", person2)


	// ============================================================
	// 5. ANONYMOUS STRUCT
	// ============================================================
	// Struct tanpa nama tipe
	// Cocok untuk kebutuhan sekali pakai
	robert := struct {
		firstName string
		lastName  string
	}{
		"Robert",
		"Josh",
	}

	fmt.Println("robert (anonymous struct):", robert)
}
