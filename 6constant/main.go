package main

import "fmt"

// ============================================================================
//                       CATATAN LENGKAP KONSTANTA DI GOLANG
// ============================================================================
//
// 1. PENGERTIAN KONSTANTA
// ---------------------
// Konstanta (constant) adalah nilai yang **tidak dapat diubah** setelah
// dideklarasikan.
//
// Konstanta biasanya digunakan untuk menyimpan nilai-nilai yang bersifat tetap
// dan tidak berubah selama program berjalan.
//
// Dalam Go, konstanta dideklarasikan menggunakan keyword `const`.
//
// ---------------------------------------------------------------------------
//
// 2. KONSTANTA BERSIFAT COMPILE-TIME
// ---------------------------------
// Konstanta **tidak boleh** berisi nilai runtime.
// Artinya, nilai yang di-assign ke konstanta harus sudah diketahui
// saat proses compile.
//
// Contoh TIDAK valid:
//     const x = time.Now()   ❌
//
// Contoh valid:
//     const x = 10           ✅
//
// ---------------------------------------------------------------------------
//
// 3. JENIS KONSTANTA DI GO
// ----------------------
//
// a. Named Constant (konstanta bertipe / bernama)
//    → konstanta yang memiliki tipe data secara eksplisit.
//
//       contoh: const radius float64 = 5.0
//
// b. Untyped Constant (konstanta tanpa tipe)
//    → tidak memiliki tipe data spesifik sampai digunakan.
//
//       contoh: const pi = 3.14
//
// Untyped constant sangat fleksibel karena bisa menyesuaikan tipe
// dengan konteks penggunaannya.
//
// ---------------------------------------------------------------------------
//
// 4. PERBEDAAN KONSTANTA BERTIPE & TANPA TIPE
// -----------------------------------------
//
// const name string = "Golang"   → konstanta bertipe (typed constant)
// const name = "Golang"          → konstanta tanpa tipe (untyped constant)
//
// Untyped constant bisa digunakan ke berbagai tipe:
//
//     var s string = name
//     var b []byte = []byte(name)
//
// ---------------------------------------------------------------------------
//
// 5. KONSTANTA TIDAK HARUS DIGUNAKAN
// ---------------------------------
// Berbeda dengan variable, konstanta **tidak wajib digunakan**
// setelah dideklarasikan.
//
// ============================================================================

// Contoh deklarasi beberapa konstanta sekaligus
const (
	pi       = 3.1415926535           // untyped constant
	greeting = "Hello, World!"        // untyped constant
	complexConst complex128 = complex(1.5, 2.5) // typed constant
)

func main() {

	// Menampilkan nilai konstanta
	fmt.Println("Nilai konstanta pi:", pi)
	fmt.Println("Nilai konstanta greeting:", greeting)
	fmt.Println("Nilai konstanta complexConst:", complexConst)

	// Contoh konstanta bertipe
	const radius float64 = 5.0

	// Menggunakan konstanta dalam perhitungan
	area := pi * radius * radius

	fmt.Println("\nLuas lingkaran dengan radius", radius, "adalah:", area)
}
