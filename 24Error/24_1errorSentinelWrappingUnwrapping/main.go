// ============================================================================
//              CATATAN LENGKAP TEKNIK ERROR HANDLING LANJUTAN DI GOLANG
// ============================================================================
//
// 1. SENTINEL ERROR
// ----------------------------------------------------------------------------
// Sentinel error adalah error "khusus" yang menandakan kondisi tertentu
// yang sangat spesifik di dalam program.
//
// Biasanya dideklarasikan sebagai variabel global (package-level),
// sehingga bisa dipakai dan dicek dari mana saja.
//
// Contoh terkenal:
//     sql.ErrNoRows  -> artinya hasil query database kosong
//
// Cara pakai:
//
//     if err == sql.ErrNoRows {
//         // handle kondisi data tidak ditemukan
//     }
//
// Kelebihan:
// • Mudah dicek pakai ==
// • Jelas maknanya (karena namanya spesifik)
//
// Kekurangan:
// • Tidak fleksibel kalau butuh banyak informasi tambahan

// ============================================================================
// 2. ERROR WRAPPING (MEMBUNGKUS ERROR)
// ----------------------------------------------------------------------------
// Error wrapping digunakan untuk MENAMBAHKAN KONTEKS tanpa menghilangkan
// error asli di dalamnya.
//
// Teknik wrapping di Go menggunakan:
//     fmt.Errorf("pesan tambahan: %w", err)
//
// Contoh:
//
//     err := someFunction()
//     if err != nil {
//         return fmt.Errorf("gagal memproses data user: %w", err)
//     }
//
// Catatan penting:
// • %w -> benar-benar membungkus error lama
// • %v -> hanya mengambil teks error, TIDAK membungkus
//
// Error yang saling membungkus ini disebut sebagai:
//     ERROR CHAIN
//
// Secara teknis, sebuah error dianggap membungkus error lain jika
// tipe error tersebut mengimplementasikan salah satu dari method berikut:
//
//     Unwrap() error
//     Unwrap() []error

// ============================================================================
// 3. UNWRAPPING ERROR (MEMBUKA BUNGKUS ERROR)
// ----------------------------------------------------------------------------
// Karena error bisa dibungkus berkali-kali, kita perlu cara untuk
// membuka dan memeriksa error di dalamnya., jadi konteksnya tuh unwrapping error tuh ambil error di level bawahnya pas termasuk yang di wrapping, bukan level terbawah yah
// tipe error buatan bisa dilakukan unwrap asal buatkan methor Unwrap() error
//
// Indikasi bahwa suatu error membungkus error lain:
//     jika e.Unwrap() != nil
//
// Contoh konsep:
//
//     err := level3()
//     if errors.Is(err, sql.ErrNoRows) {
//         // walaupun err sudah dibungkus berkali-kali,
//         // kita tetap bisa mendeteksi error aslinya
//     }
//
// Aturan penting:
// • Method Unwrap() TIDAK BOLEH mengembalikan []error yang berisi nil.
// • Jika Unwrap() mengembalikan nil, artinya error tersebut tidak membungkus apa pun.
//
// Catatan tambahan:
// • errors.Unwrap() standar TIDAK bisa membuka error hasil errors.Join()
//   karena Join menggunakan Unwrap() []error (bentuk jamak).

// ============================================================================
// 4. errors.Join() - MENGGABUNGKAN BANYAK ERROR (Go 1.20+)
// ----------------------------------------------------------------------------
// errors.Join() digunakan untuk menggabungkan banyak error menjadi satu.
//
// Contoh:
//
//     err := errors.Join(errA, errB, errC)
//
// Sifat Join():
// • Nil error akan diabaikan
// • Jika semua error nil -> hasilnya nil
// • Error hasil Join otomatis memiliki method:
//
//       Unwrap() []error
//
// Artinya: semua error di dalam Join tetap bisa diakses dan diperiksa
// menggunakan errors.Is() dan errors.As().

// ============================================================================
// RANGKUMAN CEPAT
// ----------------------------------------------------------------------------
// Sentinel error -> error khusus, dicek dengan ==
//
// Error wrapping  -> tambah konteks tanpa menghilangkan error asli
//                    pakai fmt.Errorf(... %w ...)
//
// Error chain     -> rangkaian error yang saling membungkus
//
// Unwrap          -> membuka kembali error yang dibungkus
//
// errors.Join     -> menggabungkan banyak error sekaligus (Go 1.20+)

package main

import (
	"errors"
	"fmt"
)

// implementasi tipe error wrap dan unwrap
type customErr struct{
	Message string
	Wrapped error
}

func (e customErr) Error() string{
	return fmt.Sprintf("%s : %v", e.Message, e.Wrapped)
}

func (e customErr) Unwrap() error{
	return e.Wrapped
}

// func error yang aplikasi tipe customErr
func someFunction() error{
	return customErr{"original error: something exist error", errors.New("wrapped error")}
}

func firstFunc() error{
	return fmt.Errorf("original error: terjadi error pada first Function")
}


// penerapan wrapping error
func secondFunc() error{
	firstErr := firstFunc()
	if firstErr != nil{
		return fmt.Errorf("gagal di first function: %w", firstErr)
	}
	return nil
}


func joinErr() error{
	secondErr := secondFunc()
	if secondErr != nil{
		thirdErr := errors.New("terdapat error muncul bro")
		// penerapan errors.Join
		return errors.Join(secondErr, thirdErr)
	}
	return nil
}

func main(){
	err := secondFunc()
	fmt.Println(err)

	joinerror := joinErr()
	fmt.Println(joinerror)

	// penerapan unwrapping error, ingat untuk unwrap hanya bekerja untuk Unwrap() error, bukan untuk Unwrap() []error, kalau untuk Unwrap() []error gagal, contohnya pada saat hasil dari errors.Join tidak bisa dikarenakan ini merupakan []error
	fmt.Println("unwrapping error []error")
	innerError := errors.Unwrap(joinerror) // hasil nil
	fmt.Println("inner error", innerError)

	fmt.Println("unwrapping error error")
	innerErr := errors.Unwrap(err)
	fmt.Println("inner error:", innerErr)

	// penerapan wrapped tipe error
	errCustom := someFunction()
	fmt.Println("err:", errCustom)
	unwrap1 := errors.Unwrap(errCustom) // ingat, karena customErr implementasi method Unwrap() error, maka berlaku errors.Unwrap
	fmt.Println("hasil dari unwrap1:", unwrap1)
	innerErrornya := fmt.Errorf("paling luar: %w", errCustom)
	unwrap2 := errors.Unwrap(innerErrornya)
	fmt.Println("hasil dari unwrap2:", unwrap2)
}