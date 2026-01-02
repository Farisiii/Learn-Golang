// ============================================================================
//        COMPOSITION, EMBEDDING, & PROMOTION DI GOLANG (CATATAN INGATAN)
// ============================================================================
//
// Walaupun Go mendukung paradigma Object Oriented Programming (OOP),
// Go TIDAK memiliki konsep inheritance seperti di Java / C++.
//
// Sebagai gantinya, Go menggunakan:
//   1. Composition  → "punya bagian"
//   2. Embedding    → "bagian itu dimasukkan tanpa nama"
//   3. Promotion    → "field/method bagian itu naik ke struct induk"
//
// Tujuannya: CODE REUSE tanpa kompleksitas inheritance.
//
// ---------------------------------------------------------------------------
// COMPOSITION
// ---------------------------------------------------------------------------
// Composition berarti sebuah struct *memiliki* struct lain sebagai field.
// Ini hubungan "has-a", bukan "is-a".
//
// Contoh: car HAS engine
//
// ---------------------------------------------------------------------------
// EMBEDDING
// ---------------------------------------------------------------------------
// Embedding adalah bentuk khusus dari composition di mana struct dimasukkan
// TANPA nama field:
//
//     type car struct {
//         engine   // <--- embedding
//     }
//
// Dengan embedding, Go otomatis mengaktifkan PROMOTION.
//
// ---------------------------------------------------------------------------
// PROMOTION
// ---------------------------------------------------------------------------
// Promotion adalah efek dari embedding:
// field dan method milik embedded struct bisa diakses langsung dari struct induk,
// SEOLAH-OLAH milik struct induk itu sendiri.
//
// ============================================================================

package main

import "fmt"

// ---------------------------------------------------------------------------
// STRUCT ENGINE
// ---------------------------------------------------------------------------

type engine struct {
	horsePower int
}

func (e engine) start() {
	fmt.Println("Jalankan mobil ini")
}

// ---------------------------------------------------------------------------
// STRUCT GPS
// ---------------------------------------------------------------------------

type GPS struct {
	model string
}

// ---------------------------------------------------------------------------
// STRUCT CAR (MENGGUNAKAN EMBEDDING)
// ---------------------------------------------------------------------------

type car struct {
	model string   // field milik car
	engine         // embedded struct → PROMOTION aktif
	GPS            // embedded struct → PROMOTION aktif
}

func (c car) jalan() {
	fmt.Println("mobil dalam keadaan jalan")
}

func main() {

	myCar := car{
		model:  "toyota",
		engine: engine{horsePower: 180},
		GPS:    GPS{model: "arduino"},
	}

	// -----------------------------------------------------------------------
	// CONTOH AKSES FIELD
	// -----------------------------------------------------------------------

	// Karena car memiliki field "model" sendiri,
	// dan GPS juga punya field "model",
	// maka TIDAK terjadi promotion untuk model milik GPS
	fmt.Println(myCar.model)       // → model milik car
	fmt.Println(myCar.GPS.model)   // → model milik GPS

	// horsePower tidak ada di car,
	// tapi engine di-embed,
	// maka horsePower DIPROMOSIKAN
	fmt.Println(myCar.horsePower)  // sama dengan myCar.engine.horsePower

	// -----------------------------------------------------------------------
	// CONTOH AKSES METHOD
	// -----------------------------------------------------------------------

	// start() adalah method milik engine,
	// tapi karena engine di-embed,
	// method tersebut DIPROMOSIKAN ke car
	myCar.start()

	// method milik car sendiri
	myCar.jalan()
}
