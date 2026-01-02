package main

import "fmt"

// ============================================================================
//                    CATATAN INTEGER & INTEGER TYPE DI GOLANG
// ============================================================================
//
// --------------------------- SIGNED INTEGER --------------------------------
//
// • int8   →  8-bit  → -128 s/d 127
// • int16  → 16-bit  → -32.768 s/d 32.767
// • int32  → 32-bit  → -2.147.483.648 s/d 2.147.483.647
// • int64  → 64-bit  → -9.223.372.036.854.775.808 s/d 9.223.372.036.854.775.807
//
// -------------------------- UNSIGNED INTEGER --------------------------------
//
// • uint8  →  8-bit  → 0 s/d 255
// • uint16 → 16-bit  → 0 s/d 65.535
// • uint32 → 32-bit  → 0 s/d 4.294.967.295
// • uint64 → 64-bit  → 0 s/d 18.446.744.073.709.551.615
//
// • Dalam praktik, yang paling sering digunakan:
//     int32, int64, uint32, uint64
// • Penulisan cukup dengan `int` atau `uint`
//   → ukurannya mengikuti arsitektur mesin (32-bit / 64-bit)
//
// --------------------------- SPECIAL ALIASES --------------------------------
//
// • byte → alias dari uint8
// • rune → alias dari int32 (untuk karakter Unicode)
//
// --------------------------- MEMORY CONCEPT ---------------------------------
//
// • Memilih tipe data yang tepat membantu menghemat memori
// • Sangat penting untuk aplikasi:
//     - embedded system
//     - high performance system
//     - aplikasi skala besar
//
// ============================================================================

func main() {

	// ----------------------------------------------------------------
	// UNSIGNED INTEGER
	// ----------------------------------------------------------------

	var smallPositiveNumber uint8 = 255
	fmt.Println("smallPositiveNumber (uint8):", smallPositiveNumber)

	// ----------------------------------------------------------------
	// SIGNED INTEGER
	// ----------------------------------------------------------------

	var smallPositiveNegativeNumber int8 = -128
	fmt.Println("smallPositiveNegativeNumber (int8):", smallPositiveNegativeNumber)

	// ----------------------------------------------------------------
	// DEFAULT INTEGER TYPE
	// ----------------------------------------------------------------

	// `int` ukurannya tergantung arsitektur mesin (32-bit atau 64-bit)
	var intku int = 1234567996887587
	fmt.Println("intku (int):", intku)

	// Konversi tipe
	fmt.Println("convert int8 ke int:", int(smallPositiveNegativeNumber))

	// ----------------------------------------------------------------
	// BYTE (alias uint8)
	// ----------------------------------------------------------------

	var checkByte byte = 'A' // karakter ASCII → 1 byte
	fmt.Println("checkByte (byte):", checkByte)

	// ----------------------------------------------------------------
	// RUNE (alias int32)
	// ----------------------------------------------------------------

	var checkRune rune = '世' // karakter Unicode → 3 byte dalam UTF-8
	fmt.Println("checkRune (rune):", checkRune)

	checkRune = 'B'
	fmt.Println("checkRune (rune):", checkRune)
}
