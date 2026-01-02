package main

import "fmt"

// ============================================================================
//                         CATATAN SINGKAT GOLANG
// ============================================================================
//
// 1. TYPE ALIAS / TYPE DEFINISI
// -----------------------------
// - Bisa membuat tipe baru dari tipe built-in:
//       type age int
// - Bisa membuat tipe baru dari struct yang sudah ada:
//       type student human
//
// ⚠️ Perhatian:
// - Tidak berlaku inheritance!
//   → Method dari tipe asli tidak otomatis tersedia di tipe baru
// - Contoh:
//     func (h human) getAge() int {}
//     var s student
//     s.getAge() → ERROR! Tidak bisa dipakai
//
// → Jadi tipe baru hanya "mirip" secara data, tapi tidak share method.

type age int

type human struct {
	age int
}

// Method untuk human
func (h human) getAge() int {
	return h.age
}

// student adalah tipe baru dari human, tapi tidak mewarisi method
type student human

// ============================================================================
// 2. IOTA
// -----------------------------
// - Identifier khusus untuk konstanta di Go
// - Memberikan angka otomatis naik 1 per baris
// - Berguna untuk ENUM atau flag
//
// Contoh:
type size int

const (
	ExtraSmall size = iota // 0
	Small                   // 1
	Medium                  // 2
	Large                   // 3
	ExtraLarge              // 4
)

// Fungsi untuk print size
func printSize(s size) {
	switch s {
	case ExtraSmall:
		fmt.Println("Extra Small")
	case Small:
		fmt.Println("Small")
	case Medium:
		fmt.Println("Medium")
	default:
		fmt.Println("Other / Unknown")
	}
}

// ============================================================================
// 3. MAIN
// -----------------------------
func main() {
	// 3.1 Type alias / tipe custom
	var young age = 10
	var old age = 60
	fmt.Println("Young + Old =", young+old) // 70

	// 3.2 Struct dan method
	h := human{age: 30}
	fmt.Println("Human age =", h.getAge())

	s := student{age: 10}
	fmt.Println("Student age field =", s.age)
	// fmt.Println(s.getAge()) → ERROR karena tidak berlaku inheritance

	// 3.3 Penggunaan iota
	fmt.Println("Sizes:", ExtraLarge, Large, Small) // 4 3 1
	printSize(Medium)                               // Medium
}

// ============================================================================
// CATATAN TAMBAHAN
// -----------------------------
// - iota reset setiap blok const baru
// - Method expression bisa dipakai untuk memanggil method tanpa instance, tapi receiver tetap harus disertakan
// - Tipe baru (alias atau struct baru) **tidak otomatis share method**, hanya mirip secara data
// - Gunakan pointer receiver jika ingin method mengubah isi struct
// ============================================================================
