package main

import "fmt"

// ============================================================================
//                        CATATAN ZERO VALUE DI GOLANG
// ============================================================================
//
// Zero Value adalah nilai default yang otomatis diberikan oleh Go
// ketika sebuah variabel dideklarasikan tetapi belum diberi nilai.
//
// Setiap tipe data di Go memiliki Zero Value masing-masing:
//
//   string  → ""
//   int     → 0
//   float   → 0.0
//   bool    → false
//   pointer → nil
//   slice   → nil
//   map     → nil
//   func    → nil
//   struct  → field-field di dalamnya juga zero value
//
// Go menjamin bahwa semua variabel selalu memiliki nilai yang valid.
// Tidak ada konsep "uninitialized garbage value" seperti di C/C++.
//
// ============================================================================

func main() {

	// ----------------------------------------------------------------
	// STRING ZERO VALUE
	// ----------------------------------------------------------------

	var myString string
	fmt.Println("string default value:", myString) // ""

	myString = "Hello, Go!"
	fmt.Println("string after assignment:", myString)

	// ----------------------------------------------------------------
	// INTEGER ZERO VALUE
	// ----------------------------------------------------------------

	var intKu int
	fmt.Println("int default value:", intKu) // 0

	intKu = 42
	fmt.Println("int after assignment:", intKu)

	// ----------------------------------------------------------------
	// BOOLEAN ZERO VALUE
	// ----------------------------------------------------------------

	var boolKu bool
	fmt.Println("bool default value:", boolKu) // false

	boolKu = true
	fmt.Println("bool after assignment:", boolKu)
}
