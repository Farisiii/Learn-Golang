package main

import "fmt"

// ============================================================================
//                       CATATAN LENGKAP OPERATOR DI GOLANG
// ============================================================================
//
// 1. ARITHMETIC OPERATOR
// ---------------------
// Digunakan untuk operasi matematika:
//
// +   → penjumlahan
// -   → pengurangan
// *   → perkalian
// /   → pembagian
// %   → modulus (sisa bagi)
//
// Berlaku untuk tipe numerik: int, float32, float64, dll.
//
// ---------------------------------------------------------------------------
//
// 2. BITWISE OPERATOR
// ------------------
// Digunakan untuk manipulasi bit:
//
// &   → AND
// |   → OR
// ^   → XOR
// &^  → AND NOT
// <<  → left shift
// >>  → right shift
//
// Bekerja langsung pada level bit.
//
// ---------------------------------------------------------------------------
//
// 3. UNARY OPERATOR
// ----------------
// Digunakan pada satu operand:
//
// +   → unary plus
// -   → unary minus
// ++  → increment
// --  → decrement
// !   → logical NOT
//
// ---------------------------------------------------------------------------
//
// 4. COMPARISON OPERATOR
// ---------------------
// Digunakan untuk membandingkan dua nilai:
//
// ==  → sama dengan
// !=  → tidak sama dengan
// <   → kurang dari
// <=  → kurang dari atau sama dengan
// >   → lebih dari
// >=  → lebih dari atau sama dengan
//
// Hasilnya selalu bertipe bool (true / false).
//
// ---------------------------------------------------------------------------
//
// 5. LOGICAL OPERATOR
// ------------------
// Digunakan pada operasi boolean:
//
// &&  → logical AND
// ||  → logical OR
//
// ---------------------------------------------------------------------------
//
// 6. OPERATOR LAINNYA
// ------------------
// &   → mengambil alamat memori suatu variabel (pointer)
// *   → dereference (mengakses nilai dari alamat memori)
// <-  → operator channel (kirim / terima data)
//
// ============================================================================

func main() {

	// =========================================================
	// CONTOH PENGGUNAAN COMPARISON & LOGICAL OPERATOR
	// =========================================================

	var a bool            // default = false
	var b bool = true

	// OR (||)
	fmt.Println("a || b:", a || b)

	// AND (&&)
	fmt.Println("a && b:", a && b)

	// NOT (!)
	fmt.Println("!a:", !a)

	// COMPARISON
	x := 10
	y := 20

	fmt.Println("\nPerbandingan:")
	fmt.Println("x == y:", x == y)
	fmt.Println("x != y:", x != y)
	fmt.Println("x < y :", x < y)
	fmt.Println("x <= y:", x <= y)
	fmt.Println("x > y :", x > y)
	fmt.Println("x >= y:", x >= y)
}
