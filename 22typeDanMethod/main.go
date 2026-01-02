package main

import "fmt"

// ============================================================================
//                CATATAN LENGKAP TYPE, METHOD, & RECEIVER DI GOLANG
// ============================================================================
//
// Konsep ini merupakan fondasi penting dalam desain program Go, khususnya
// untuk membangun sistem backend yang terstruktur, modular, dan mudah dirawat.
//
// ============================================================================
//
// 1. TIPE DATA (USER-DEFINED TYPES)
// ---------------------------------------------------------------------------
// Selain tipe bawaan (int, string, bool, dll), Go memungkinkan kita
// membuat **tipe data sendiri** menggunakan kata kunci `type`.
//
// Bentuk umum:
//   type NamaTipe dasarTipe
//
// User-defined type berguna untuk:
// - memberi makna semantik pada data
// - meningkatkan keterbacaan kode
// - membangun model domain aplikasi
//
// Jenis user-defined type:
//
// A. Tipe dari Tipe Dasar / Komposit
//    --------------------------------
//    Contoh: membuat tipe TodoList dari slice string
//
//       type TodoList []string
//
//    TodoList tetap berperilaku seperti []string, tetapi sekarang
//    memiliki identitas tipe sendiri dan dapat memiliki method.
//
// B. Struct (Tipe Data Kompleks)
//    --------------------------------
//    Struct digunakan untuk mengelompokkan berbagai field data
//    menjadi satu kesatuan (mirip objek).
//
//       type User struct {
//           ID   int
//           Name string
//       }
//
// ============================================================================
//
// 2. APA ITU METHOD?
// ---------------------------------------------------------------------------
// Method adalah **fungsi yang dimiliki oleh suatu tipe data** tertentu.
//
// Berbeda dengan fungsi biasa, method:
// - selalu terikat pada satu tipe data (receiver)
// - dipanggil menggunakan dot notation
//
// Bentuk umum method:
//
//   func (receiver NamaTipe) NamaMethod(parameter) returnType {
//       // logika method
//   }
//
// Contoh pemanggilan:
//
//   user.PrintName()
//
// Catatan penting:
// - Go **tidak mendukung method overloading**
//   (tidak boleh ada dua method dengan nama yang sama pada satu tipe).
//
// ============================================================================
//
// 3. TIPE PENERIMA (RECEIVER)
// ---------------------------------------------------------------------------
// Receiver menentukan **bagaimana method berinteraksi dengan data**.
//
// Terdapat dua jenis receiver:
//
// A. Value Receiver
//    --------------------------------
//    Receiver menerima **salinan nilai** dari data.
//
//       func (u User) UpdateName(name string)
//
//    Ciri-ciri:
//    - Tidak mengubah data asli
//    - Aman untuk tipe kecil
//    - Cocok untuk operasi baca (read-only)
//
// B. Pointer Receiver
//    --------------------------------
//    Receiver menerima **alamat memori** data.
//
//       func (u *User) UpdateName(name string)
//
//    Ciri-ciri:
//    - Bisa mengubah nilai data asli
//    - Lebih efisien untuk struct besar
//    - Wajib digunakan bila method memodifikasi data
//
//		perlu diperhatikan method dengan pointer receiver harus atasi juga kasus nil pointer receiver
//
// Aturan praktis:
// - Jika satu method memakai pointer receiver,
//   sebaiknya semua method pada tipe itu juga memakai pointer receiver
//   demi konsistensi.
//
// ============================================================================
//
// 4. TIPE ABSTRAK VS TIPE KONKRIT
// ---------------------------------------------------------------------------
//
// A. Abstract Type
//    --------------------------------
//    Menjelaskan **apa yang bisa dilakukan** oleh suatu objek,
//    bukan bagaimana caranya.
//
//    Contoh:
//      - interface
//      - function type
//
//    Interface mendefinisikan kontrak perilaku tanpa menyimpan data.
//
// B. Concrete Type
//    --------------------------------
//    Menjelaskan **bagaimana sesuatu dilakukan** dan
//    menyimpan data yang sesungguhnya.
//
//    Contoh:
//      - struct
//      - tipe data yang memiliki field dan method
//
// Hubungan:
// - Concrete type mengimplementasikan abstract type
// - Go menggunakan **implicit interface implementation**
//   (tidak perlu keyword `implements`).
//
// ============================================================================
//
// Kesimpulan:
// ---------------------------------------------------------------------------
// Type → membangun identitas data
// Method → memberi perilaku pada data
// Receiver → mengontrol bagaimana data diperlakukan
// Abstract type → mendefinisikan kontrak perilaku
// Concrete type → merealisasikan perilaku dan menyimpan data
//
// ============================================================================

type person struct {
	name string
	age int
}

func (p person) GetDetails() string{
	return fmt.Sprintf("Halo, perkenalkan nama saya %s, saya memiliki umur %d", p.name, p.age)
}

type rectangle struct{
	length float64
	width float64
}

// value receiver, tidak bisa ubah value karena yang di copy adalah value
func(kotak *rectangle) Area() float64{
	return kotak.length * kotak.width
}

// kasus pointer receiver, jadi bisa ubah value karena yang dicopy alamat
func (kotak *rectangle) setLength(newLength float64){
	kotak.length = newLength
}

// perhatikan, demi konsistensi, harusnya method Area() juga menggunakan pointer receiver, walaupun yang dilakukan access value bukan change value
// func (kotak *rectangle) Area() float64{

// }

// Catatan penting:
// Jika sebuah method menggunakan **pointer receiver**, maka method tersebut
// **harus mempertimbangkan kemungkinan receiver bernilai nil**.
//
// Hal ini penting karena method dengan pointer receiver tetap bisa dipanggil
// meskipun variabelnya adalah **nil pointer**. Jika tidak ditangani,
// pengaksesan field akan menyebabkan **panic (nil pointer dereference)**.
//
// Contoh implementasi yang aman:
//
func (kotak *rectangle) Area2() float64 {
    if kotak == nil {
        return 0
    }
    return kotak.width * kotak.length
}



func main(){
	person1 := person{"Faris", 21}
	kotak1 := rectangle{length: 32, width:15}

	dataPerson1 := person1.GetDetails()
	fmt.Println(dataPerson1)
	luasKotak1 := kotak1.Area()
	fmt.Println("luas kotak1 adalah", luasKotak1, "cm persegi")

	fmt.Println("panjang kotak 1 awal", kotak1.length)
	kotak1.setLength(3)
	fmt.Println("panjang kotak 1 setelah diubah", kotak1.length)

	// ini error efek tidak atasi nil
	var kotak2 *rectangle // kotak2 merupakan nil pointer
	// luasKotak2 := kotak2.Area()
	// fmt.Println(luasKotak2)

	// harusnya pake ini
	luasKotak2 := kotak2.Area2()
	fmt.Println(luasKotak2)

	ubahPanjang(kotak1, 14)
	fmt.Println(kotak1)
	ubahPanjangPointer(&kotak1, 14)
	fmt.Println(kotak1)
}

// Catatan penting:
// Meskipun method `setLength` menggunakan **pointer receiver**,
// function ini tetap **tidak mengubah data asli** karena parameter `kotak`
// diterima sebagai **salinan dari struct** `rectangle`.
//
// Artinya, yang diubah oleh `setLength` hanyalah salinan lokal,
// bukan objek `rectangle` yang asli di luar function.
func ubahPanjang(kotak rectangle, newLength float64) {
	kotak.setLength(newLength)
}

// Solusi yang benar:
// Parameter function harus berupa **pointer ke struct**,
// sehingga yang disalin **alamat memori**.
// Dengan demikian, perubahan akan langsung memengaruhi
// objek `rectangle` yang asli.
func ubahPanjangPointer(kotak *rectangle, newLength float64) {
	kotak.setLength(newLength)
}
