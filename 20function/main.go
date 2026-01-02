// ============================================================================
//                        CATATAN LENGKAP FUNCTION DI GOLANG
// ============================================================================
//
// ---------------------------------------------------------------------------
// 1. KONSEP DASAR FUNCTION
// ---------------------------------------------------------------------------
// Function adalah blok kode yang dapat dipanggil ulang.
// Function digunakan untuk memecah program menjadi bagian-bagian kecil
// sehingga program lebih terstruktur, mudah dibaca, dan mudah dirawat.
//
// Di Go, function memiliki karakteristik:
// - Boleh tanpa parameter
// - Boleh tanpa return value
// - Bisa memiliki lebih dari satu return value
//
// Bentuk umum deklarasi:
//     func namaFunction(parameter) returnType {
//         // isi function
//     }
//
// Catatan penting tentang parameter:
// Jika parameter function tidak menggunakan pointer dan memakai value,
// maka data yang diterima function adalah salinan (copy) dari data asli.
// Proses penyalinan ini menimbulkan biaya tambahan pada CPU dan memory bandwidth,
// terutama jika struct berukuran besar.
//
// Namun, hal ini bukan berarti kita harus selalu menggunakan pointer.
// Pointer memiliki konsekuensi: data menjadi mutable dari banyak tempat,
// alur perubahan data lebih sulit dilacak, dan sering kali menyebabkan
// alokasi ke heap yang menambah beban kerja Garbage Collector.
//
// Oleh karena itu, penggunaan pointer sebaiknya dilakukan ketika memang diperlukan,
// misalnya untuk mengubah data asli, menghindari copy struct besar, atau berbagi state.
// Untuk struct kecil atau data yang hanya dibaca, penggunaan value justru lebih aman,
// lebih bersih, dan lebih mudah dipahami.
//
//
// ---------------------------------------------------------------------------
// 2. MULTIPLE RETURN VALUE
// ---------------------------------------------------------------------------
// Function di Go dapat mengembalikan lebih dari satu nilai.
// Biasanya digunakan untuk mengembalikan data + status / error.
//
// Contoh:
//     func getData() (string, int) { ... }
//
// ---------------------------------------------------------------------------
// 3. VARIADIC FUNCTION
// ---------------------------------------------------------------------------
// Variadic function adalah function yang menerima jumlah parameter
// yang tidak tetap.
//
// Ciri:
// - Ditulis menggunakan "..."
// - Di dalam function, parameter tersebut otomatis menjadi slice
// - Hanya boleh satu variadic parameter
// - Variadic parameter harus berada di posisi terakhir
//
// Contoh:
//     func sum(nums ...int) int
//
// ---------------------------------------------------------------------------
// 4. FIRST-CLASS FUNCTION
// ---------------------------------------------------------------------------
// Di Go, function adalah first-class citizen, artinya:
// - Function bisa disimpan ke dalam variabel
// - Function bisa dikirim sebagai parameter
// - Function bisa dijadikan return value
//
// ---------------------------------------------------------------------------
// 5. FUNCTION SEBAGAI TYPE
// ---------------------------------------------------------------------------
// Kita dapat membuat alias type untuk sebuah function
// agar kode lebih rapi dan mudah dibaca.
//
// Contoh:
//     type Operation func(int, int) int
//
// ---------------------------------------------------------------------------
// 6. ANONYMOUS FUNCTION
// ---------------------------------------------------------------------------
// Anonymous function adalah function tanpa nama.
// Biasanya digunakan untuk operasi singkat, callback, atau closure.
//
// Contoh:
//     func(a int, b int) int { return a + b }
//
// ---------------------------------------------------------------------------
// 7. CLOSURE
// ---------------------------------------------------------------------------
// Closure adalah function yang dapat mengakses variabel
// di luar scope function tersebut.
//
// Ciri penting closure:
// - Closure menyimpan REFERENSI ke variabel luar
// - Closure dapat membaca dan memodifikasi variabel tersebut
// - Setiap closure memiliki environment sendiri
//
// ---------------------------------------------------------------------------
// 8. FUNCTION FACTORY
// ---------------------------------------------------------------------------
// Function factory adalah function yang menghasilkan function,
// biasanya berupa closure.
//
// Setiap pemanggilan factory akan menghasilkan closure
// dengan environment yang terpisah.
//
// ---------------------------------------------------------------------------
// 9. CALLBACK FUNCTION
// ---------------------------------------------------------------------------
// Callback adalah function yang dikirim sebagai parameter
// untuk dipanggil kembali oleh function lain.
//
// ---------------------------------------------------------------------------
// 10. DEFER
// ---------------------------------------------------------------------------
// Defer adalah perintah untuk menunda eksekusi sebuah pemanggilan function
// sampai function tempat ia berada selesai dieksekusi.

// perhatikan lagi yah function tempat ia berada selesai di eksekusi, jadi misal dijalankan func x pada func main, func x di dalamnya terjadi defer, maka defer di dalam func x tidak menunggu func main selesai, tapi menunggu func x selesai saja, maka defer itu lanjut, nah lanjut kode selanjutnya di func main 
//
// Aturan dan perilaku penting defer:
//
// 1. DIEKSEKUSI TERAKHIR (LIFO - Last In, First Out)
//
// Jika dalam satu function terdapat banyak defer:
//
//     defer A
//     defer B
//     defer C
//
// Maka urutan eksekusi saat function selesai:
//     C → B → B
//
// 2. NILAI ARGUMEN DISIMPAN SAAT DEFER DIPANGGIL
//
// Ketika baris defer dijalankan, semua argumen function langsung
// dievaluasi dan DISALIN saat itu juga.
//
// Contoh:
//     x := 10
//     defer fmt.Println(x)
//     x = 20
//
// Output: 10
//
// 3. DEFER TETAP DIJALANKAN WALAU ADA RETURN
//
// Urutan eksekusi:
//     1. Hitung nilai return
//     2. Jalankan semua defer
//     3. Function selesai
//
// ---------------------------------------------------------------------------
// DEFER & CLOSURE
// ---------------------------------------------------------------------------
// Pada defer terdapat perbedaan penting:
//
// - Argumen function → disalin saat defer dibuat
// - Variabel closure → direferensikan
//
// Artinya, closure membaca nilai variabel terbaru
// saat deferred function dieksekusi.
//
// ---------------------------------------------------------------------------
// RINGKASAN MODEL MENTAL
// ---------------------------------------------------------------------------
// Defer menyimpan "call frame":
// - Argumen → disalin
// - Closure variable → direferensikan
// Semua defer dieksekusi di akhir function secara LIFO.
// Catatan tentang exit dan defer: defer hanya dijalankan ketika sebuah function keluar secara normal (melalui return atau mencapai akhir blok function). Jika program dihentikan menggunakan os.Exit(), maka proses function exit dilewati oleh runtime Go sehingga seluruh defer yang ada di function tersebut tidak akan dieksekusi, termasuk defer di dalam main(). Dengan kata lain, ketika os.Exit() dipanggil, program berhenti seketika sehingga semua kode di bawahnya — termasuk seluruh defer — tidak pernah dijalankan. Oleh karena itu, defer sangat bergantung pada mekanisme function exit; jika function exit tidak terjadi karena exit paksa, maka defer juga tidak akan terjadi., contoh liat exit di func deferExample, jangan lupa matikan lagi exitnya

//
//
// ============================================================================

package main

import (
	"fmt"
	"os"
)

// ============================================================================
// TYPE ALIAS UNTUK FUNCTION
// ============================================================================
// Operation adalah alias type untuk function yang menerima 2 int
// dan mengembalikan 1 int
type Operation func(int, int) int

func main() {

	// =====================================================================
	// 1. FUNCTION DASAR
	// =====================================================================

	// Memanggil function tanpa parameter & tanpa return
	sayHello()

	// Function dengan parameter & return
	text := greeting("Faris")
	fmt.Println(text)

	// Function dengan multiple return
	full, length := fullName("Faris", "Ahmad")
	fmt.Println(full, "length:", length)

	// =====================================================================
	// 2. VARIADIC FUNCTION
	// =====================================================================

	// Mengirim banyak argumen langsung
	fmt.Println("Sum:", sum(1, 2, 3, 4))

	// Mengirim slice ke variadic function dengan ...
	nums := []int{5, 6, 7}
	fmt.Println("Sum:", sum(nums...))

	// =====================================================================
	// 3. FIRST-CLASS FUNCTION
	// =====================================================================

	// Function disimpan ke dalam variabel
	join := func(a, b string) string {
		return a + " " + b
	}

	// Function dikirim sebagai parameter ke function lain
	fmt.Println(makeName("John", "Doe", join))

	// =====================================================================
	// 4. FUNCTION MENGEMBALIKAN FUNCTION
	// =====================================================================

	// operator mengembalikan function
	add := operator("add")
	fmt.Println(add(10, 5))

	// =====================================================================
	// 5. FUNCTION SEBAGAI TYPE
	// =====================================================================

	// Menggunakan alias type Operation
	var multiply Operation = operator("multiply")
	fmt.Println(multiply(4, 3))

	// =====================================================================
	// 6. CLOSURE (READ ONLY)
	// =====================================================================

	x := 10

	// Closure membaca variabel luar x
	readOnly := func(n int) int {
		return x + n
	}

	fmt.Println(readOnly(5))

	// =====================================================================
	// 7. CLOSURE (STATEFUL)
	// =====================================================================

	// Setiap makeCounter() menciptakan environment baru
	counter := makeCounter()
	fmt.Println(counter()) // 1
	fmt.Println(counter()) // 2
	fmt.Println(counter()) // 3

	// =====================================================================
	// 8. CALLBACK FUNCTION
	// =====================================================================

	data := []int{2, 3, 4}

	// Anonymous function dipakai sebagai callback
	result := mapSlice(data, func(n int) int {
		return n * n
	})

	fmt.Println(result)

	// =====================================================================
	// 9. DEFER
	// =====================================================================

	// Memanggil function yang di dalamnya menggunakan defer
	value := deferExample() // karena di sini eksekusi exit, maka nanti defer atau print di bawah ini tidak berjalan
	fmt.Println("return:", value)

	// Contoh defer + closure
	message := "Hello "

	printLater := func(name string) {
		// message adalah variabel closure (direferensikan)
		fmt.Println(message + name)
	}

	defer printLater("Alice")
	message = "Hi "
	fmt.Println("check exit di sini") // ini tidak bekerja kalau exit aktif
}

// =====================================================================
// IMPLEMENTASI FUNCTION
// =====================================================================

func sayHello() {
	fmt.Println("Hello world")
}

func greeting(name string) string {
	return "Hello " + name
}

func fullName(first, last string) (string, int) {
	text := first + " " + last
	return text, len(text)
}

// Variadic function → parameter numbers otomatis jadi slice
func sum(numbers ...int) int {
	total := 0
	for _, n := range numbers {
		total += n
	}
	return total
}

// Function menerima function sebagai parameter
func makeName(a, b string, fn func(string, string) string) string {
	return fn(a, b)
}

// Function mengembalikan function
func operator(kind string) func(int, int) int {
	switch kind {
	case "add":
		return func(a, b int) int { return a + b }
	case "multiply":
		return func(a, b int) int { return a * b }
	default:
		return nil
	}
}

// Function factory + closure
func makeCounter() func() int {
	count := 0

	// Closure menyimpan state count
	return func() int {
		count++
		return count
	}
}

// Callback untuk slice
func mapSlice(nums []int, fn func(int) int) []int {
	result := make([]int, len(nums))
	for i, v := range nums {
		result[i] = fn(v)
	}
	return result
}

// Contoh defer
func deferExample() int {
	x := 10

	// Argumen x disalin saat defer dibuat
	defer fmt.Println("defer x:", x)

	x += 10
	fmt.Println("x now:", x)

	os.Exit(1)
	defer fmt.Println("jalankan exit dulu")

	return x
}
