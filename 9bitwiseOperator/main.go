package main

import (
	"fmt"
	"strconv"
)

// ============================================================================
//                   CATATAN LENGKAP BITWISE OPERATOR DI GOLANG
// ============================================================================
//
// 1. PENGERTIAN BITWISE OPERATOR
// -----------------------------
// Bitwise operator bekerja langsung pada level bit (0 dan 1).
//
// Operator yang tersedia di Go:
//
// |   → OR        → true jika salah satu bit = 1
// &   → AND       → true jika kedua bit = 1
// ^   → XOR       → true jika kedua bit berbeda
// &^  → AND NOT   → true jika bit pertama = 1 dan bit kedua = 0
// ^x  → INVERSION → membalik setiap bit
// <<  → LEFT SHIFT  → geser bit ke kiri
// >>  → RIGHT SHIFT → geser bit ke kanan
//
// ---------------------------------------------------------------------------
//
// 2. REPRESENTASI BILANGAN BINER
// ------------------------------
// Komputer menyimpan angka dalam bentuk biner.
// Contoh:
// 10 = 00001010
//  3 = 00000011
//
// Untuk menampilkan biner digunakan:
//     strconv.FormatUint(number, 2)
//
// Number dikonversi dulu ke uint64 agar aman lintas platform.
//
// ============================================================================

func main() {

	// =========================================================
	// NILAI AWAL
	// =========================================================

	var a uint8 = 10 // 00001010
	var b uint8 = 3  // 00000011

	// tampilkan nilai biner
	binerA := strconv.FormatUint(uint64(a), 2)
	binerB := strconv.FormatUint(uint64(b), 2)

	fmt.Println("Nilai a:", a, "→ biner:", binerA)
	fmt.Println("Nilai b:", b, "→ biner:", binerB)

	// =========================================================
	// OR (|)
	// =========================================================
	// 00001010
	// 00000011
	// --------
	// 00001011 → 11

	hasilOr := a | b
	fmt.Println("\nOR:", hasilOr, "→ biner:", strconv.FormatUint(uint64(hasilOr), 2))

	// =========================================================
	// AND (&)
	// =========================================================
	// 00001010
	// 00000011
	// --------
	// 00000010 → 2

	hasilAnd := a & b
	fmt.Println("AND:", hasilAnd, "→ biner:", strconv.FormatUint(uint64(hasilAnd), 2))

	// =========================================================
	// XOR (^)
	// =========================================================
	// 00001010
	// 00000011
	// --------
	// 00001001 → 9

	hasilXor := a ^ b
	fmt.Println("XOR:", hasilXor, "→ biner:", strconv.FormatUint(uint64(hasilXor), 2))

	// =========================================================
	// AND NOT (&^)
	// =========================================================
	// 00001010
	// 00000011
	// --------
	// 00001000 → 8

	hasilAndNot := a &^ b
	fmt.Println("AND NOT:", hasilAndNot, "→ biner:", strconv.FormatUint(uint64(hasilAndNot), 2))

	// =========================================================
	// INVERSION (^x)
	// =========================================================
	// 00001010
	// --------
	// 11110101 → 245

	hasilInversion := ^a
	fmt.Println("INVERSION:", hasilInversion, "→ biner:", strconv.FormatUint(uint64(hasilInversion), 2))

	// =========================================================
	// LEFT SHIFT (<<)
	// =========================================================
	// 00001010 << 2 = 00101000 → 40

	hasilLeftShift := a << 2
	fmt.Println("LEFT SHIFT:", hasilLeftShift, "→ biner:", strconv.FormatUint(uint64(hasilLeftShift), 2))

	// =========================================================
	// RIGHT SHIFT (>>)
	// =========================================================
	// 00001010 >> 2 = 00000010 → 2

	hasilRightShift := a >> 2
	fmt.Println("RIGHT SHIFT:", hasilRightShift, "→ biner:", strconv.FormatUint(uint64(hasilRightShift), 2))
}
