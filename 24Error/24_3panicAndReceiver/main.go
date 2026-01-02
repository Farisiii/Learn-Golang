// ============================================================================
//                                PANIC DI GOLANG
// ============================================================================
//
// panic terjadi ketika program masuk ke kondisi fatal dan tidak bisa melanjutkan
// eksekusi secara normal.
//
// Contoh panic otomatis:
// • akses index array di luar batas
// • dereference nil pointer
//
// Panic juga bisa dibuat manual:
//     panic("pesan error")
//
// Parameter panic bisa bertipe apa pun.
//
// Saat panic terjadi:
// • eksekusi kode normal berhenti
// • SEMUA defer yang masih aktif di call stack akan dijalankan
// • setelah semua defer selesai, program crash
//
// Satu-satunya yang bisa menghentikan eksekusi defer adalah:
//     os.Exit()
//
// ============================================================================
//                                RECOVER
// ============================================================================
//
// recover() digunakan untuk MENANGKAP panic supaya program tidak langsung crash.
//
// ⚠️ recover() hanya bekerja jika dipanggil di dalam function yang di-defer.
//
// recover() mengembalikan nilai yang dikirim ke panic().
// Jika tidak ada panic, recover() mengembalikan nil.
//
// recover bukan pengganti try-catch.
// Tujuannya untuk shutdown yang rapi (graceful) atau mengubah panic menjadi error.

package main

import "fmt"

func function1(){
	defer func(){
		fmt.Println("jalankan defer function 1")
	}()
}

func function2(){
	defer func(){
		fmt.Println("jalankan defer function 2")
	}()

	// defer di function2 mendaftarkan pemanggilan myRecover() ke stack defer milik function2.
	// Ketika terjadi panic di dalam function2,
	// Go akan mengeksekusi semua defer di stack function2, termasuk myRecover().
	// Di dalam myRecover(), recover() dapat menangkap panic tersebut
	// karena recover() berjalan di call stack yang sama dengan panic.
	defer myRecover()
	panic("function 2 panic")
}

func myRecover(){
	if r := recover(); r != nil{
		fmt.Println("recovered from panic:", r)
	}
}

func main(){
	function1()

	// contoh recover
	exampleRecover()

	// contoh panic
	function2()
	fmt.Println("program main")
}

func exampleRecover(){
	defer func(){
		if r := recover(); r != nil{
			fmt.Println("recovered from panic:", r)
		}
	}()
	panic("panic recover")
}