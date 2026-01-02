// ============================================================================
//                         INTERFACE DI GOLANG
// ============================================================================
//
// Interface adalah tipe *abstrak* yang merepresentasikan *perilaku*
// (apa yang bisa dilakukan), bukan *data*.
//
// Interface berisi kumpulan *method signature* (kontrak perilaku).
// Interface tidak memiliki field dan tidak menyimpan nilai.
//
// ---------------------------------------------------------------------------
// IMPLEMENTASI INTERFACE
// ---------------------------------------------------------------------------
// Suatu tipe DIANGGAP mengimplementasikan sebuah interface
// jika dan hanya jika ia memiliki SELURUH method di dalam interface tersebut.
//
// Implementasi bersifat:
//   • IMPLICIT
//   • OTOMATIS
//   • BERDASARKAN KEC0C0KAN METHOD
//
// Tidak ada keyword `implements` di Go.
//
// Satu tipe dapat mengimplementasikan banyak interface sekaligus.
//
// ---------------------------------------------------------------------------
// POLYMORPHISM
// ---------------------------------------------------------------------------
// Interface adalah fondasi polymorphism di Go.
//
// Polymorphism berarti:
//   "Satu function → banyak perilaku berbeda"
//
// Ketika sebuah function menerima interface sebagai parameter,
// berbagai tipe berbeda dapat masuk ke function tersebut,
// dan method yang dipanggil akan menyesuaikan dengan tipe sebenarnya.
//
// ---------------------------------------------------------------------------
// PENAMAAN INTERFACE
// ---------------------------------------------------------------------------
// Konvensi umum: nama interface berakhiran "-er"
//
// Contoh di standard library:
//   io.Reader, io.Writer, fmt.Stringer, http.Handler
//
// ---------------------------------------------------------------------------
// EMBEDDING PADA INTERFACE
// ---------------------------------------------------------------------------
// Interface dapat di-embed ke interface lain.
// Interface hasil embedding mewarisi seluruh method interface yang di-embed.
//
// Ini memungkinkan pembuatan kontrak perilaku yang lebih besar
// dari kontrak-kontrak kecil.
//
// ---------------------------------------------------------------------------
// EMPTY INTERFACE
// ---------------------------------------------------------------------------
// empty interface = interface{}
// alias modern: any
//
// Empty interface dapat menyimpan nilai dari TIPE APAPUN,
// karena setiap tipe di Go memiliki nol atau lebih method,
// sehingga cocok dengan kontrak kosong interface{}.
//
// Empty interface sering digunakan untuk data yang tipenya
// belum diketahui saat compile time.
//
// Zero value dari interface / any adalah nil.
//
// ---------------------------------------------------------------------------
// TYPE ASSERTION
// ---------------------------------------------------------------------------
// Type assertion digunakan untuk mengetahui tipe asli
// di balik sebuah nilai interface.
//
// Bentuk aman:
//     value, ok := someInterface.(T)
//
// Jika `ok` = false, berarti tipe tidak cocok.
// Jika assertion gagal tanpa `ok`, program akan PANIC.
//
// ---------------------------------------------------------------------------
// TYPE SWITCH
// ---------------------------------------------------------------------------
// Type switch digunakan ketika ingin mengecek banyak tipe sekaligus
// terhadap sebuah nilai interface.
//
// Pengecekan dilakukan dalam blok switch.
// Saat sebuah case cocok, variabel akan otomatis
// diperlakukan sebagai tipe tersebut di dalam blok.
//
// ---------------------------------------------------------------------------
// PERILAKU KHUSUS NIL PADA INTERFACE
// ---------------------------------------------------------------------------
// Interface sebenarnya menyimpan dua hal:
//   • tipe konkret
//   • nilai konkret
//
// Interface dianggap nil hanya jika:
//   tipe = nil DAN nilai = nil
//
// Jika interface menyimpan (tipe=*T, nilai=nil),
// maka interface TIDAK dianggap nil.
//
// Ini sering menjadi sumber bug jika tidak dipahami.
// ============================================================================


package main

import "fmt"

// ---------------------------------------------------------------------------
// INTERFACE SHAPE
// ---------------------------------------------------------------------------

type shape interface {
	Area() float64
}

// ---------------------------------------------------------------------------
// TIPE RECTANGLE
// ---------------------------------------------------------------------------

type rectangle struct {
	height float64
	width  float64
}

// rectangle mengimplementasikan interface shape
func (r rectangle) Area() float64 {
	return r.height * r.width
}

// ---------------------------------------------------------------------------
// TIPE CIRCLE
// ---------------------------------------------------------------------------

type circle struct {
	radius float64
}

// circle mengimplementasikan interface shape
func (c circle) Area() float64 {
	return 3.14 * c.radius * c.radius
}

// ---------------------------------------------------------------------------
// TIPE SQUARE (TIDAK IMPLEMENT SHAPE)
// ---------------------------------------------------------------------------

type square struct {
	sisi float64
}

// square TIDAK memiliki method Area(),
// maka square BUKAN shape

// ===========================================================================
// EMBEDDING PADA INTERFACE
// ===========================================================================
//
// Interface juga bisa di-*embed* ke interface lain.
// Artinya interface baru mewarisi semua method interface lama.

type benda interface {
	Name() string
	shape   // embedding interface shape
}

// ---------------------------------------------------------------------------
// TIPE TRIANGLE
// ---------------------------------------------------------------------------

type triangle struct {
	alas   float64
	tinggi float64
}

// triangle mengimplementasikan shape
func (t triangle) Area() float64 {
	return 0.5 * t.alas * t.tinggi
}

// triangle juga mengimplementasikan Name()
// maka triangle otomatis menjadi tipe benda
func (t triangle) Name() string {
	return "segitiga"
}

// ===========================================================================
// EMPTY INTERFACE
// ===========================================================================
//
// empty interface = interface{}
// alias modern: any
//
// Artinya: "bisa menyimpan nilai dari tipe APAPUN"
//
// Zero value dari interface / any adalah nil

func printValue(value any) {
	fmt.Println(value)
}

func main() {

	// -----------------------------------------------------------------------
	// POLYMORPHISM DENGAN INTERFACE
	// -----------------------------------------------------------------------

	rectangleKu := rectangle{13, 14}
	circleKu := circle{15.4}

	shapes := []shape{rectangleKu, circleKu}

	for _, s := range shapes {
		printArea(s)
	}

	squareKu := square{16}
	// printArea(squareKu) // ERROR → square bukan shape
	fmt.Println(squareKu)

	// -----------------------------------------------------------------------
	// EMBEDDING INTERFACE
	// -----------------------------------------------------------------------

	segitiga := triangle{12, 15}
	printArea(segitiga)   // triangle adalah shape
	printBenda(segitiga)  // triangle juga benda

	// -----------------------------------------------------------------------
	// EMPTY INTERFACE
	// -----------------------------------------------------------------------

	dataKu := []any{12, "makan dan minum", false, 32.3}

	for _, value := range dataKu {
		printValue(value)
	}

	var tipeMbuh any = "madang"

	// -----------------------------------------------------------------------
	// TYPE ASSERTION
	// -----------------------------------------------------------------------
	//
	// Digunakan untuk mengetahui tipe asli di balik interface.
	// Harus pakai bentuk aman (value, ok)

	if str, ok := tipeMbuh.(string); ok {
		fmt.Printf("%s memiliki tipe string\n", str)
	}

	// Jika salah dan tidak pakai ok → PANIC

	if integer, ok := tipeMbuh.(int); ok {
		fmt.Printf("%d memiliki tipe integer\n", integer)
	}

	// -----------------------------------------------------------------------
	// TYPE SWITCH
	// -----------------------------------------------------------------------

	switchCheckType(tipeMbuh)
	for _, value := range dataKu {
		switchCheckType(value)
	}

	// -----------------------------------------------------------------------
	// PERILAKU NIL PADA INTERFACE
	// -----------------------------------------------------------------------

	var s *string
	var i any

	fmt.Println(s == nil) // true
	fmt.Println(i == nil) // true

	i = s
	fmt.Println(i == nil) // false !!
	// Karena interface sekarang menyimpan:
	// (type=*string, value=nil)
	// sehingga interface itu sendiri tidak nil
}

// ---------------------------------------------------------------------------
// FUNGSI DENGAN PARAMETER INTERFACE
// ---------------------------------------------------------------------------

func printArea(s shape) {
	fmt.Println("dimiliki luas sebesar", s.Area())
}

func printBenda(b benda) {
	fmt.Printf("dimiliki benda bernama %s dengan luas sebesar %2.f\n", b.Name(), b.Area())
}

// ---------------------------------------------------------------------------
// TYPE SWITCH
// ---------------------------------------------------------------------------

func switchCheckType(value any) {
	switch value.(type) {
	case int:
		fmt.Println(value, "ini memiliki tipe integer")
	case string:
		fmt.Println(value, "ini memiliki tipe string")
	case bool:
		fmt.Println(value, "ini memiliki tipe bool")
	default:
		fmt.Println(value, "dah males nebak")
	}
}
