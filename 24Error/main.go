// ============================================================================
//                           ERROR HANDLING DI GOLANG
// ============================================================================
//
// 1. KENAPA GO TIDAK MENGGUNAKAN TRY-CATCH
// ----------------------------------------------------------------------------
// Di banyak bahasa lain, error ditangani dengan try-catch.
// Go sengaja menghindari pendekatan tersebut karena:
//
// • Kompleksitas
//   Banyaknya blok try-catch membuat alur program melompat-lompat,
//   sulit dibaca, dan sulit dirawat.
//
// • Keamanan Kode & Kedisiplinan Programmer
//   Compiler Go sangat ketat: semua nilai yang dibuat harus digunakan.
//   Dengan menjadikan error sebagai nilai return, programmer "dipaksa"
//   untuk selalu mengecek apakah terjadi error atau tidak.
//
// Hasilnya: alur program lebih jelas, lebih aman, dan lebih mudah dipelihara.
//
//
//
// 2. KONSEP DASAR ERROR DI GO
// ----------------------------------------------------------------------------
// • Go tidak memiliki mekanisme try-catch.
// • Penanganan error dilakukan dengan pengecekan kondisi menggunakan if.
// • Jika sebuah function bisa menghasilkan error,
//   maka error diletakkan sebagai return value TERAKHIR.
// • Pesan error di Go sebaiknya:
//     - tidak diawali huruf kapital
//     - tidak diakhiri tanda titik
//   karena pesan error sering digabungkan dengan konteks lain.
//
//
//
// 3. INTERFACE ERROR
// ----------------------------------------------------------------------------
// Di balik layar, error di Go hanyalah sebuah interface sederhana.
// Interface tersebut hanya memiliki satu method:
//
//     Error() string
//
// Artinya, tipe data apa pun akan dianggap sebagai error
// selama ia memiliki method Error() yang mengembalikan string.
//
//
//
// 4. CARA MEMBUAT ERROR DI GO
// ----------------------------------------------------------------------------
// Terdapat tiga cara utama untuk membuat error:
//
// • Implementasi Interface
//   Membuat struct sendiri yang memiliki method Error() string.
//
// • errors.New()
//   Digunakan untuk membuat error sederhana berupa pesan teks statis.
//
// • fmt.Errorf()
//   Digunakan jika ingin membuat pesan error yang mengandung variabel
//   (menggunakan format string).
//
// ============================================================================

package main

import (
	"errors"
	"fmt"
)

// implementasi interface
type customErr struct{
	code int
	message string
}

// perhatikan method ini otomatis dijalankan saat melakukan variabel bertipe customErr sebagai string
func (c customErr) Error() string{
	return fmt.Sprintf("Error %d:%s", c.code, c.message)
}
// Oke, jadi perhatikan kembali:
//
// Karena `error` itu adalah sebuah interface,
// dan interface `error` hanya mensyaratkan satu method, yaitu:
//
//     Error() string
//
// Maka, jika kita membuat sebuah tipe data (struct atau tipe lain)
// yang memiliki method `Error()` dengan return type `string`,
// tipe tersebut otomatis mengimplementasikan interface `error`.
//
// Akibatnya, nilai dari tipe tersebut juga dapat diperlakukan sebagai `error`.


func main() {

	// =====================================================================
	// CONTOH 1 — ERROR HANDLING DENGAN errors.New()
	// =====================================================================
	// Pada contoh ini, function bagi() menggunakan errors.New()
	// untuk menghasilkan error dengan pesan statis.
	// Ingat: walaupun parameter errors.New() berupa string,
	// nilai kembalian function tersebut bertipe `error`.
	// =====================================================================

	result, err := bagi(10, 0)
	if err != nil {
		fmt.Println("err:", err)

		// PENTING:
		// Jika error terjadi, alur normal program HARUS dihentikan.
		// Tanpa return, baris di bawahnya tetap dijalankan,
		// sehingga program bisa menggunakan nilai `result`
		// yang sebenarnya tidak valid akibat error.
		// Inilah sebabnya return sangat penting dalam error handling di Go.
		return
	}

	fmt.Println("hasilnya:", result)


	// =====================================================================
	// CONTOH 2 — ERROR HANDLING DENGAN fmt.Errorf()
	// =====================================================================
	// fmt.Errorf() digunakan ketika pesan error perlu menyertakan
	// nilai variabel di dalamnya (string formatting).
	// Sangat cocok untuk membuat pesan error yang lebih informatif.
	// =====================================================================

	result, err = bagi2(12.4, 0)
	if err != nil {
		fmt.Println("err:", err)

		// Sekali lagi:
		// error memutus alur normal eksekusi program,
		// maka kita harus menghentikan fungsi dengan return.
		return
	}

	fmt.Println("hasilnya:", result)


	// =====================================================================
	// CONTOH 3 — ERROR HANDLING DENGAN CUSTOM ERROR
	// =====================================================================
	// Pada contoh ini, function bagi3() mengembalikan custom error,
	// yaitu tipe struct yang mengimplementasikan interface `error`
	// dengan memiliki method Error() string.
	//
	// Karena customErr memiliki method Error(),
	// maka ia otomatis dianggap sebagai tipe `error` oleh Go.
	// =====================================================================

	result, err = bagi3(12.4, 0)
	if err != nil {

		// Ketika err dicetak, Go akan memanggil method Error()
		// milik customErr di balik layar. hal ini karena fmt secara eksplisit dirancang untuk kenali interface error, jadi misal fmt tau tipe itu error, maka otomatis jalanin gitu method Error() nya
		// Method tersebut mengembalikan string yang kemudian ditampilkan.
		fmt.Println("err:", err)

		// Seperti contoh sebelumnya, eksekusi normal harus dihentikan.
		return
	}

	fmt.Println("hasilnya:", result)
}


// =====================================================================
// IMPLEMENTASI FUNCTION PEMBAGIAN
// =====================================================================


// ---------------------------------------------------------
// 1. Implementasi error dengan errors.New()
// ---------------------------------------------------------
// Cocok untuk pesan error sederhana dan statis.
func bagi(a, b float64) (float64, error) {
	if b == 0 {

		// Parameter berupa string,
		// tetapi nilai yang dikembalikan bertipe `error`
		return 0, errors.New("tidak bisa dibagi 0")
	}

	return a / b, nil
}


// ---------------------------------------------------------
// 2. Implementasi error dengan fmt.Errorf()
// ---------------------------------------------------------
// Digunakan jika pesan error perlu memuat nilai variabel.
func bagi2(a, b float64) (float64, error) {
	if b == 0 {

		// %.2f artinya tampilkan float dengan 2 angka di belakang koma
		return 0, fmt.Errorf(
			"tidak bisa dilakukan membagi %.2f dengan %.2f",
			a, b,
		)
	}

	return a / b, nil
}


// ---------------------------------------------------------
// 3. Implementasi custom error (interface error)
// ---------------------------------------------------------
// customErr adalah struct yang mengimplementasikan interface `error`
// karena memiliki method Error() string.
func bagi3(a, b float64) (float64, error) {
	if b == 0 {

		return 0, customErr{
			code:    1,
			message: fmt.Sprintf(
				"muncul error karena %.2f tidak bisa digunakan untuk membagi",
				b,
			),
		}
	}

	return a / b, nil
}
