package main

import "fmt"

// ============================================================================
//                    CATATAN LENGKAP CODE BLOCK & SCOPE DI GOLANG
// ============================================================================
//
// Code block = bagian kode yang dibungkus `{}`
// Scope = wilayah di mana suatu variabel dapat diakses.
//
// Konsep ini sangat penting karena:
// - menentukan umur hidup variabel
// - mencegah konflik nama
// - menjaga keamanan & keterbacaan program
//
// ============================================================================
//
// 1. LEVEL SCOPE DI GOLANG
// ---------------------------------------------------------------------------
// Dari yang terluas ke yang tersempit:
//
// 1) Universal Block → built-in seperti len, cap, make, append
// 2) Package Block   → seluruh file dalam package yang sama
// 3) File Block      → scope dalam satu file
// 4) Function Block  → scope di dalam function
// 5) Inner Block     → scope di dalam if / for / block `{}`
//
// ============================================================================
//
// 2. SHADOWING
// ---------------------------------------------------------------------------
// Shadowing terjadi ketika variabel di scope lebih kecil
// memakai nama yang sama dengan scope luar.
//
// Ini berbahaya karena membuat kode membingungkan.
//
// ============================================================================

// =========================
// Package Scope
// =========================
// Variabel ini bisa diakses oleh seluruh file dalam package main
var a int = 10

func main() {

	// ============================================================
	// Function Scope
	// ============================================================
	// Variabel b hanya hidup di dalam fungsi main
	b := 20

	fmt.Println("a di function:", a) // akses package scope
	fmt.Println("b di function:", b) // akses function scope

	// ============================================================
	// Inner Block Scope
	// ============================================================
	{
		// Block ini masih bisa mengakses a dan b
		fmt.Println("a di dalam block:", a)
		fmt.Println("b di dalam block:", b)

		// Variabel c hanya hidup di block ini
		c := 30
		fmt.Println("c di dalam block:", c)
	}

	// ============================================================
	// Setelah keluar dari block
	// ============================================================
	// a dan b masih hidup
	fmt.Println("a di luar block:", a)
	fmt.Println("b di luar block:", b)

	// c sudah mati di sini → ERROR jika diakses
	// fmt.Println(c) // ❌ tidak dikenal

	// ============================================================
	// Akses struct dari file lain dalam package yang sama
	// ============================================================
	// Semua file dalam satu folder + package = satu scope package
	var rebahan1 = Rebahan{
		nama: "Andi",
		umur: 28,
	}

	fmt.Println("rebahan1 dari util.go:", rebahan1)
}

// ============================================================================
// CONTOH SHADOWING (JANGAN DITIRU)
// ============================================================================
//
// var a int = 10
//
// func main() {
// 	fmt.Println("a di main:", a)
//
// 	if true {
// 		a := 15 // ini membuat a BARU, menutup a yang lama
// 		fmt.Println("a di if:", a)
// 	}
//
// 	// kembali ke a yang lama
// 	fmt.Println("a setelah if:", a)
// }
//
// Output:
// 10
// 15
// 10
//
// Ini sangat membingungkan dan rawan bug.
//
