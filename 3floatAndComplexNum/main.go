package main

import "fmt"

// ============================================================================
//                    CATATAN FLOAT & COMPLEX DI GOLANG
// ============================================================================
//
// --------------------------- FLOAT -----------------------------------------
//
// • Go memiliki dua tipe floating-point:
//     - float32 → 32-bit, presisi ±6–7 digit desimal
//     - float64 → 64-bit, presisi ±15–16 digit desimal
//
// • Default tipe floating di Go adalah **float64**
// • float adalah **signed** → bisa menyimpan nilai negatif
//
// Dalam penggunaan sehari-hari, **float64 lebih sering digunakan**
// karena presisinya lebih tinggi dan error pembulatan lebih kecil.
//
// --------------------------- COMPLEX ---------------------------------------
//
// • Go menyediakan tipe bilangan kompleks:
//     - complex64  → real(float32) + imag(float32)
//     - complex128 → real(float64) + imag(float64)
//
// • Bilangan kompleks sering dipakai pada komputasi ilmiah,
//   pemrosesan sinyal, grafika, dan analisis numerik.
//
// • Fungsi bawaan:
//     - complex(real, imag) → membuat bilangan kompleks
//     - real(z)            → mengambil bagian real
//     - imag(z)            → mengambil bagian imajiner
//
// ============================================================================

func main() {

	// ----------------------------------------------------------------
	// FLOAT
	// ----------------------------------------------------------------

	// Mendeklarasikan float32 (presisi lebih kecil)
	var floatKecil float32 = 3.14159265
	fmt.Println("floatKecil (float32):", floatKecil)

	// Mendeklarasikan float64 (presisi lebih besar)
	var floatBesar float64 = 3.14159265358979323846
	fmt.Println("floatBesar (float64):", floatBesar)

	// Konversi dari float64 ke float32
	// Nilai akan kehilangan sebagian presisi
	floatKecil = float32(floatBesar)
	fmt.Println("floatKecil setelah konversi dari floatBesar:", floatKecil)

	// ----------------------------------------------------------------
	// COMPLEX
	// ----------------------------------------------------------------

	// Membuat bilangan kompleks bertipe complex128
	// Bagian real = 2.596678579578596
	// Bagian imajiner = 3.523224324342343
	var complexBesar complex128 = complex(2.596678579578596, 3.523224324342343)
	fmt.Println("complexBesar (complex128):", complexBesar)

	// Mengambil bagian real
	fmt.Println("Bagian real complexBesar:", real(complexBesar))

	// Mengambil bagian imajiner
	fmt.Println("Bagian imajiner complexBesar:", imag(complexBesar))

	// Konversi dari complex128 ke complex64
	// Presisi berkurang karena real & imag berubah dari float64 ke float32
	var complexKecil complex64 = complex64(complexBesar)
	fmt.Println("complexKecil setelah konversi dari complexBesar (complex64):", complexKecil)
}
