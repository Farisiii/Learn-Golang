// ============================================================================
//                    CATATAN LENGKAP POINTER & PARAMETER DI GOLANG
// ============================================================================
//
// KALIMAT PALING PENTING DI GO:
// ➜ Semua parameter function di Go DI-COPY.
//   Bedanya hanya: yang di-copy itu NILAI atau ALAMAT.
//
// ============================================================================
// 1. KONSEP DASAR MEMORY & POINTER
// ============================================================================
//
// Inisialisasi variabel mengalokasikan memory untuk menyimpan sebuah nilai.
// Setiap variabel yang benar-benar disimpan di memory memiliki alamat memory.
//
// Pointer adalah variabel yang menyimpan ALAMAT memory dari variabel lain.
// Semua pointer, apa pun tipe datanya, memiliki ukuran yang sama.
// Zero value dari pointer adalah nil (tidak menunjuk ke mana pun).
//
// Operator penting:
// &  → mengambil alamat memory
// *  → mengambil / mengubah nilai dari alamat tersebut
//
// pointer menyimpan alamat
// dereferencing = membuka alamat untuk membaca / menulis nilai
//
// ============================================================================
// 2. ATURAN PENTING: LITERAL & CONSTANT
// ============================================================================
//
// Pointer TIDAK BISA dibuat dari literal dan constant:
//
// p := &10        // ❌
// p := &"hello"   // ❌
//
// const x = 10
// p := &x         // ❌
//
// Alasan:
// literal dan constant tidak memiliki alamat memory yang stabil.
//
// Namun, pointer BISA dibuat dari nilai primitive
// selama nilainya disimpan di variabel:
//
// x := 10
// p := &x         // ✅
//
// ============================================================================
// 3. NIL POINTER & RUNTIME PANIC
// ============================================================================
//
// Pointer yang belum menunjuk ke apa pun bernilai nil.
// Melakukan dereference pada nil pointer menyebabkan runtime panic.
//
// var p *int
// *p = 10         // ❌ panic
//
// Cara benar:
//
// var p *int
// x := 10
// p = &x
// fmt.Println(*p) // ✅
//
// Intinya:
// *pointer TIDAK BOLEH dilakukan jika pointer masih nil.
//
// ============================================================================
// 4. POINTER & STRUCT
// ============================================================================
//
// type Mobil struct {
//     nama  string
//     harga int
// }
//
// func updateHarga(m *Mobil, harga int) {
//     m.harga = harga // sama dengan (*m).harga
// }
//
// Penulisan *m.harga adalah SALAH.
//
// ============================================================================
// 5. NIL vs ZERO VALUE
// ============================================================================
//
// Ada nilai → 0, "", false
// Tidak ada nilai sama sekali → nil
//
// Function bisa return:
// return &data  → ada data
// return nil    → tidak ada data
//
// ============================================================================
// 6. POINTER & PERFORMA
// ============================================================================
//
// Kirim struct besar sebagai value → copy besar → mahal.
// Kirim pointer → hanya copy alamat → murah.
//
// Tapi jangan selalu pakai pointer.
// Pointer membuat data mutable dari banyak tempat
// dan sering memaksa data ke heap → beban Garbage Collector.
//
// Gunakan pointer hanya saat perlu.
//
// ============================================================================
// 7. ATURAN EMAS PARAMETER FUNCTION
// ============================================================================
//
// Di Go, SEMUA parameter di-copy.
//
// Kirim value:
//   data di-copy → perubahan di function TIDAK memengaruhi data asli.
//
// Kirim pointer:
//   alamat di-copy → perubahan di function memengaruhi data asli.
//
// ============================================================================
// 8. MAP & SLICE (PERILAKU KHUSUS)
// ============================================================================
//
// MAP:
// Map membawa referensi ke data.
// Ubah isi map di function → SELALU terlihat di luar.
//
// SLICE:
// Slice berisi: [pointer ke array, length, capacity]
// Ubah s[i] → data asli berubah.
//
// ============================================================================
// 9. HAL PENTING TENTANG append PADA SLICE
// ============================================================================
//
// func tambah(s []int) {
//     s = append(s, 99)
// }
//
// append bisa membuat array baru di belakang layar.
// Yang di-copy ke function hanya "header slice".
// Perubahan length sering tidak terlihat di luar.
//
// ============================================================================
// RANGKUMAN SUPER SINGKAT
// ============================================================================
//
// Kirim value   → data di-copy → tidak mengubah data asli
// Kirim pointer → alamat di-copy → bisa mengubah data asli
// Map           → referensi ke data → perubahan selalu terlihat
// Slice         → referensi ke data → isi berubah, append bisa membingungkan
//
// ============================================================================
// KALIMAT KUNCI UNTUK DIINGAT SEUMUR HIDUP:
//
// "Go selalu copy parameter. Bedanya hanya yang di-copy itu nilai atau alamat."
// ============================================================================

package main

import (
	"errors"
	"fmt"
)

type student struct{
	firstName string
	lastName string
}

type dataLengkapSiswa struct{
	nama string
	umur int
	hobi string
	skor []int
}

func main(){
	a := 10
	// bukan pointer, nilai a tidak berubah
	increment(a)
	fmt.Println("value dari a", a)

	// dengan pointer, value a nantinya akan berubah
	incrementPointer(&a)
	fmt.Println("value dari a", a)

	// aplikasi pointer dalam struct
	Faris := student{firstName: "Faris", lastName: "Akhmad"}
	Habib := student{"Habib", "Ismail"}

	updateLastName(&Faris, "Joko")
	fmt.Println("data mahasiswa ada 2\n", Faris)

	// penerapan error dan nil dalam pointer
	previousFN, err := updateFNPointer(&Habib, "Salma")
	if err == nil {
		fmt.Println(*previousFN)
	}

	FarisDataLengkap := dataLengkapSiswa{nama: "Habib Akhmad Al Farisi"}
	pretierData(&FarisDataLengkap)

	// check slice parameter
	// versi capacity masih bisa append
	sliceku := make([]int, 5, 10)
	sliceFunc(sliceku)
	fmt.Println(sliceku)

	// versi tidak cukup cap nya
	sliceku2 := []int{10, 12, 14}
	sliceFunc(sliceku2)
	fmt.Println(sliceku2)
// TIDAK TERJADI PERUBAHAN PADA ELEMEN PERTAMA.
// Hal ini terjadi karena operasi append di dalam fungsi
// menyebabkan alokasi underlying array baru akibat capacity tidak mencukupi.
// Setelah append, slice di dalam fungsi menunjuk ke underlying array baru,
// sehingga perubahan nilai pada index 0 hanya memengaruhi slice tersebut.
// Slice di luar fungsi tetap menunjuk ke underlying array lama,
// sehingga nilainya tidak berubah.


// penerapan pada map
	myMap := map[string]int{
		"a": 1,
		"b": 2,
	}

	// myMap1 := make(map[string]int, 10)

	mapFunc(myMap)
	fmt.Println(myMap)

	// Karena fungsi mapFunc2 melakukan reassign map,
	// variabel map di dalam fungsi menjadi menunjuk ke map baru.
	// Map di luar fungsi tetap menunjuk ke map lama,
	// sehingga perubahan di dalam fungsi tidak memengaruhi map di luar.
	myMap2 := map[string]int{"a": 1}
	mapFunc2(myMap2)
	fmt.Println(myMap2)
}

func increment(x int){
	x++
}

// perhatikan jangan lupa tipenya harus pointer yah
func incrementPointer(x *int){
	*x++
}

func updateLastName(dataStudent *student, newLastName string){
	dataStudent.lastName = newLastName
}

// penerapan error
// Pointer digunakan untuk membedakan makna nilai return. Jika function mengembalikan string biasa, maka zero value dari string adalah "", yang bisa menimbulkan ambiguitas: apakah memang nama sebelumnya kosong, atau sebenarnya tidak ada data sama sekali. Dengan menggunakan *string, function bisa mengembalikan nil untuk menyatakan tidak ada data, dan tetap bisa mengembalikan alamat string ketika data memang ada. Jadi pointer di sini dipakai sebagai penanda keberadaan data, bukan sekadar alat performa.
func updateFNPointer(DataStudent *student, firstName string) (*string, error){
	if firstName == ""{
		return nil, errors.New("Data First Name baru kosong") // karena new name kosong, maka tidak ada nama sebelumny
	}
	previousFN := DataStudent.firstName
	DataStudent.firstName = firstName
	return &previousFN, nil
}

// Sebenarnya parameter function bisa saja tidak menggunakan pointer dan cukup memakai value. Namun, pada kasus ini dipilih menggunakan pointer karena struct dianggap cukup besar (copy alamat lebih sedikit dibanding copy data struct). Jika memakai value, maka Go akan membuat salinan (copy) dari seluruh isi struct setiap kali function dipanggil. Proses penyalinan ini menimbulkan biaya tambahan pada CPU dan memory bandwidth, sehingga kurang efisien untuk struct berukuran besar.
func pretierData(data *dataLengkapSiswa){
	fmt.Println("nama lengkapnya dia adalah", data.nama, data.hobi)
}

// penerapan slice 
func sliceFunc(s []int) {
	// s diterima sebagai COPY dari slice header (pass by value).
	// Slice header berisi:
	// - pointer ke underlying array
	// - length (len)
	// - capacity (cap)

	s = append(s, 10)
	// Jika append(s, 10) dijalankan:
	//
	// 1. Jika capacity masih cukup:
	//    - append TIDAK mengalokasikan underlying array baru
	//    - elemen baru ditulis ke underlying array yang sama
	//    - slice header hasil append (variabel s) memiliki len yang bertambah
	//    - slice di luar fungsi tetap memiliki len lama
	//    - elemen hasil append berada di luar batas len slice luar,
	//      sehingga tidak terlihat saat slice luar diakses atau dicetak
	//
	// 2. Jika capacity tidak cukup:
	//    - append mengalokasikan underlying array baru
	//    - pointer pada slice header hasil append menunjuk ke array baru
	//    - slice di luar fungsi tetap menunjuk ke array lama
	//    - perubahan elemen pada slice hasil append tidak terlihat di luar fungsi
	//
	// Catatan penting:
	// Yang berubah akibat append hanyalah slice header hasil append (variabel s).
	// Slice header asli di luar fungsi (pointer, len, dan cap) tidak pernah berubah.

	s[0] = 100 // Mengubah elemen pada underlying array
	// Perubahan ini akan terlihat di luar fungsi
	// selama s masih menunjuk ke underlying array yang sama
}


// penerapan pada map
// Map dikirim ke fungsi sebagai copy dari map header.
// Header map berisi pointer ke struktur hash table internal.
// Selama map tidak di-reassign ke map baru,
// perubahan key-value akan selalu terlihat di luar fungsi.
func mapFunc(m map[string]int) {
	m["a"] = 100
	m["z"] = 10000
}

// asalkan tidak dilakukan reassign pada map
func mapFunc2(m map[string]int) {
	m = make(map[string]int) // ini dilakukan reassign
	m["c"] = 3
}


