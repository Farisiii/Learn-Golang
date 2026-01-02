package main

import "fmt"

// ============================================================================
//                         CATATAN LENGKAP SWITCH DI GOLANG
// ============================================================================
//
// 1. KONSEP DASAR SWITCH
// --------------------
// Switch di Golang digunakan untuk melakukan percabangan logika berdasarkan
// suatu kondisi atau nilai tertentu.
// Berbeda dengan beberapa bahasa lain, switch di Go:
// - Tidak memerlukan keyword `break` (break otomatis setelah satu case cocok)
// - Mendukung berbagai gaya penulisan
// - Aman dari fall-through secara default
//
// Bentuk umum:
//     switch expression {
//     case value:
//         // aksi
//     default:
//         // aksi default
//     }
//
// ---------------------------------------------------------------------------
//
// 2. SWITCH BERDASARKAN VALUE
// --------------------------
// Switch ini membandingkan langsung nilai expression dengan setiap case.
// Eksekusi berhenti pada case pertama yang cocok.
//
// ---------------------------------------------------------------------------
//
// 3. SWITCH DENGAN INISIALISASI VALUE
// ----------------------------------
// Go mengizinkan deklarasi variabel langsung di dalam switch.
// Variabel tersebut hanya hidup di dalam scope switch.
//
// ---------------------------------------------------------------------------
//
// 4. SWITCH TANPA VALUE (BOOLEAN SWITCH)
// -------------------------------------
// Jika tidak ada expression setelah keyword switch,
// maka Go menganggapnya sebagai: switch true
// Setiap case harus berupa kondisi boolean.
//
// ---------------------------------------------------------------------------
//
// 5. MULTIPLE CONDITION DALAM SATU CASE
// ------------------------------------
// Satu case dapat menampung lebih dari satu nilai pemicu.
//
// ---------------------------------------------------------------------------
//
// 6. FALLTHROUGH
// -------------
// `fallthrough` memaksa eksekusi case berikutnya
// tanpa memeriksa kecocokan kondisi.
// Secara default, Go TIDAK melakukan fallthrough.
//
// ============================================================================

func main() {

	// =========================================================
	// VARIABEL DASAR YANG DIGUNAKAN OLEH SEMUA SWITCH
	// =========================================================
	day := "senin"

	// =========================================================
	// SWITCH BERDASARKAN VALUE
	// =========================================================
	// switch akan mencocokkan nilai `day` dengan setiap case
	// Eksekusi berhenti saat menemukan case pertama yang cocok
	switch day {
	case "senin":
		fmt.Println("hari ini harus masuk") // dieksekusi karena cocok
	case "selasa":
		fmt.Println("nikmatnya")
	default:
		fmt.Println("kapan weekend broo")
	}

	// =========================================================
	// SWITCH DENGAN INISIALISASI
	// =========================================================
	// day diubah ke rune agar panjang string dihitung sebagai karakter unicode
	dayRune := []rune(day)

	// lenString hanya hidup di dalam blok switch
	switch lenString := len(dayRune); lenString {
	case 4:
		fmt.Println("ini genap")
	case 3:
		fmt.Println("ini merupakan angka ganjil")
	default:
		fmt.Println("rebahan doang")
	}

	// =========================================================
	// SWITCH TANPA VALUE (BOOLEAN SWITCH)
	// =========================================================
	// Ini setara dengan: switch true
	// Setiap case berisi ekspresi boolean
	switch {
	case day == "senin":
		fmt.Println("hari ini harus masuk")
	case day == "selasa":
		fmt.Println("nikmatnya")
	default:
		fmt.Println("kapan weekend broo")
	}

	// =========================================================
	// MULTIPLE CONDITION DALAM SATU CASE
	// =========================================================
	skor := 80

	// Case pertama akan aktif jika skor == 75 ATAU skor == 90
	switch skor {
	case 75, 90:
		fmt.Println("lulus")
	case 80:
		fmt.Println("nice try")
	default:
		fmt.Println("ngulang dulu bos")
	}

	// =========================================================
	// PENGGUNAAN FALLTHROUGH
	// =========================================================
	// Secara default Go tidak melakukan fallthrough
	// fallthrough memaksa eksekusi case berikutnya tanpa cek kondisi

	switch {
	case skor >= 90:
		fmt.Println("skor anda A")
	case skor < 90 && skor >= 80:
		fmt.Println("skor anda B")
		fallthrough // paksa masuk ke case di bawahnya
	case skor >= 85:
		// Akan tetap dieksekusi meskipun skor >= 85 tidak dicek lagi
		fmt.Println("LULUS")
	default:
		fmt.Println("TIDAK LULUS")
	}

	// =========================================================
	// RINGKASAN EKSEKUSI UNTUK skor = 80
	// =========================================================
	// skor < 90 && skor >= 80  → true → cetak "skor anda B"
	// fallthrough             → paksa masuk case berikut
	// cetak "LULUS"
}
