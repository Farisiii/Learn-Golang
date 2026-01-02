package main

import "fmt"

// ============================================================================
//                           CATATAN LENGKAP GOTO DI GOLANG
// ============================================================================
//
// 1. KONSEP DASAR GOTO
// ------------------
// `goto` digunakan untuk memindahkan alur eksekusi program
// langsung ke suatu label tertentu di dalam function yang sama.
//
// Tujuan utama goto biasanya untuk:
// - Mengelola alur keluar (early exit)
// - Menyatukan proses cleanup
// - Menyederhanakan error handling kompleks
//
// 2. BATASAN GOTO DI GOLANG
// ----------------------
// - Hanya boleh lompat dalam function yang sama
// - Tidak boleh melompati deklarasi variabel
// - Tidak boleh masuk ke block yang membuat variabel baru belum siap
//
// 3. KAPAN GOTO BOLEH DIPAKAI
// ------------------------
// - Cleanup terpusat
// - Error handling kompleks
// - Menghindari nested if yang terlalu dalam
//
// 4. KAPAN GOTO TIDAK DISARANKAN
// ----------------------------
// - Untuk logika bisnis normal
// - Untuk membuat alur seperti spaghetti code
//
// ============================================================================

func main() {

	// =====================================================================
	// CONTOH GOTO DALAM LOOP
	// =====================================================================
	// Loop ini berjalan dari i = 2 sampai 7
	// Ketika i == 5, program langsung melompat ke label `end`
	// tanpa menyelesaikan sisa iterasi loop

	for i := 2; i < 8; i++ {

		// Saat i sama dengan 5, eksekusi berpindah ke label end
		if i == 5 {
			goto end
		}

		// Baris ini hanya dieksekusi jika i != 5
		fmt.Println("nilai i:", i)
	}

	// Baris ini hanya dijalankan jika loop selesai normal
	// Dalam kasus ini: TIDAK AKAN DIEKSEKUSI
	fmt.Println("bapakmu sapa")

end:
	// Program langsung lompat ke sini ketika goto dipanggil
	// Seluruh sisa loop dan kode di atas label ini dilewati
	fmt.Println("Akhiri kode")
	fmt.Println(100)

	// =====================================================================
	// RINGKASAN EKSEKUSI
	// =====================================================================
	// Output:
	// 2
	// 3
	// 4
	// Akhiri kode
	// 100
	//
	// Perhatikan bahwa:
	// - 5 tidak dicetak
	// - "bapakmu sapa" tidak dicetak
	// karena goto melompati seluruh sisa blok
}

// =====================================================================
// PERBANDINGAN POLA CLEANUP
// =====================================================================

// =========================
// Menggunakan goto cleanup
// =========================
//
// Pola ini sering dipakai di kode sistem & low-level Go
// karena menghasilkan satu titik keluar function
// dan memastikan semua resource dibersihkan rapi.
//
// func process(data string) error {
// 	result := "temporary state"
//
// 	if !validate(data) {
// 		goto fail
// 	}
//
// 	parsed, err := parse(data)
// 	if err != nil {
// 		goto fail
// 	}
//
// 	if err := compute(parsed); err != nil {
// 		goto fail
// 	}
//
// 	fmt.Println("success:", result)
// 	return nil
//
// fail:
// 	// Seluruh jalur error masuk ke sini
// 	result = ""
// 	fmt.Println("rollback:", result)
// 	return errors.New("process failed")
// }

// =========================
// Tanpa goto (lebih berantakan)
// =========================
//
// func process(data string) error {
// 	result := ""
//
// 	if !validate(data) {
// 		result = ""
// 		return errors.New("invalid data")
// 	}
//
// 	parsed, err := parse(data)
// 	if err != nil {
// 		result = ""
// 		return err
// 	}
//
// 	if err := compute(parsed); err != nil {
// 		result = ""
// 		return err
// 	}
//
// 	return nil
// }
