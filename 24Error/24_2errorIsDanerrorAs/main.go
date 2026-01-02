// ============================================================================
//          PANDUAN LENGKAP: errors.Is() dan errors.As()
//          Untuk dibaca ulang 6 bulan kemudian!
// ============================================================================

package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// ============================================================================
//                              ERROR CHAIN
// ============================================================================
// Error chain adalah error yang dibungkus berkali-kali seperti boneka rusia.
//
// Contoh:
//     error asli     : "database connection failed"
//     dibungkus 1x   : "failed to get user: database connection failed"
//     dibungkus 2x   : "HTTP handler error: failed to get user: database connection failed"
//
// Untuk membuat error chain, gunakan %w dalam fmt.Errorf:
//     fmt.Errorf("pesan baru: %w", errorLama)

// ============================================================================
//                           1. errors.Is()
// ============================================================================
// KAPAN PAKAI: Ketika kamu ingin cek "apakah error ini (atau yang dibungkus di dalamnya)
//              adalah error X yang spesifik?"
//
// ANALOGI: Seperti cek "apakah di dalam kotak hadiah berlapis ini ada mainan robot?"
//
// FUNGSI: Menelusuri error chain dan cek apakah ada error yang SAMA dengan target
//
// SINTAKS: errors.Is(err, targetError)
//          - err: error yang mau dicek (bisa error chain)
//          - targetError: error spesifik yang dicari (biasanya sentinel error)

// Contoh 1: Sentinel error (error yang didefinisikan sebagai variabel global)
var (
	ErrNotFound     = errors.New("data tidak ditemukan")
	ErrUnauthorized = errors.New("tidak punya akses")
	ErrTimeout      = errors.New("timeout")
)

func getUser(id int) error {
	// Simulasi: user tidak ditemukan
	return fmt.Errorf("gagal mengambil user %d: %w", id, ErrNotFound)
}

func contohErrorsIs() {
	fmt.Println("=== CONTOH errors.Is() ===")
	
	err := getUser(123)
	
	// ❌ CARA LAMA (SALAH jika error sudah dibungkus):
	// if err == ErrNotFound {  // ini tidak akan match!
	//     fmt.Println("User tidak ditemukan")
	// }
	
	// ✅ CARA BENAR:
	if errors.Is(err, ErrNotFound) {
		fmt.Println("✅ User tidak ditemukan (detected pakai errors.Is)")
	}
	
	if errors.Is(err, ErrUnauthorized) {
		fmt.Println("User tidak punya akses")
	} else {
		fmt.Println("❌ Bukan masalah authorization")
	}
}

// Contoh 2: Real world - cek file tidak ada
func contohCheckFile() {
	fmt.Println("\n=== CONTOH errors.Is() - File Check ===")
	
	_, err := os.Open("file_tidak_ada.txt")
	if err != nil {
		// fs.ErrNotExist adalah sentinel error dari package fs
		if errors.Is(err, fs.ErrNotExist) {
			fmt.Println("✅ File tidak ada (detected pakai errors.Is)")
		} else {
			fmt.Println("❌ Error lain:", err)
		}
	}
}

// ============================================================================
//                           2. errors.As()
// ============================================================================
// KAPAN PAKAI: Ketika kamu ingin ambil error dengan TIPE tertentu dan akses field-nya
//
// ANALOGI: Seperti buka kotak hadiah berlapis, cari "apakah ada cokelat merek Silverqueen?"
//          Kalau ada, ambil cokelatnya dan cek tanggal kadaluarsanya
//
// FUNGSI: Menelusuri error chain, cari error dengan TIPE tertentu, lalu COPY ke variabel
//
// SINTAKS: errors.As(err, &target)
//          - err: error yang mau dicek
//          - &target: POINTER ke variabel yang akan diisi dengan error yang ditemukan

// ============================================================================
//        ATURAN EMAS: Kapan pakai pointer vs nilai di errors.As?
// ============================================================================
//
// LIHAT ERROR METHOD RECEIVER-NYA!
//
// Jika method Error() pakai receiver NILAI:
//     func (e MyError) Error() string { ... }
//     Maka deklarasi: var target MyError
//
// Jika method Error() pakai receiver POINTER:
//     func (e *MyError) Error() string { ... }
//     Maka deklarasi: var target *MyError
//
// TIPS: 99% error di Go pakai pointer receiver, jadi biasanya pakai *MyError

// ----------------------------------------------------------------------------
// Contoh 1: Custom error dengan POINTER RECEIVER (paling umum)
// ----------------------------------------------------------------------------
type DatabaseError struct {
	Query      string
	StatusCode int
	Message    string
}

// ⭐ PERHATIKAN: receiver-nya POINTER (*DatabaseError)
func (e *DatabaseError) Error() string {
	return fmt.Sprintf("DB Error [%d]: %s (query: %s)", e.StatusCode, e.Message, e.Query)
}

func queryDatabase() error {
	// Simulasi error database
	dbErr := &DatabaseError{
		Query:      "SELECT * FROM users",
		StatusCode: 500,
		Message:    "connection timeout",
	}
	return fmt.Errorf("database operation failed: %w", dbErr)
}

func contohErrorsAsPointer() {
	fmt.Println("\n=== CONTOH errors.As() - POINTER RECEIVER ===")
	
	err := queryDatabase()
	
	// ✅ DEKLARASI: var target *DatabaseError (pakai pointer karena receiver pointer)
	var dbErr *DatabaseError
	
	if errors.As(err, &dbErr) {
		fmt.Println("✅ Ditemukan DatabaseError:")
		fmt.Printf("   Query: %s\n", dbErr.Query)
		fmt.Printf("   Status: %d\n", dbErr.StatusCode)
		fmt.Printf("   Message: %s\n", dbErr.Message)
	}
}

// ----------------------------------------------------------------------------
// Contoh 2: Custom error dengan VALUE RECEIVER (jarang dipakai)
// ----------------------------------------------------------------------------
type ValidationError struct {
	Field   string
	Message string
}

// ⭐ PERHATIKAN: receiver-nya NILAI (ValidationError, bukan pointer)
func (e ValidationError) Error() string {
	return fmt.Sprintf("validation error on field '%s': %s", e.Field, e.Message)
}

func validateUser() error {
	// Simulasi validation error (return NILAI, bukan pointer)
	return ValidationError{
		Field:   "email",
		Message: "invalid email format",
	}
}

func contohErrorsAsValue() {
	fmt.Println("\n=== CONTOH errors.As() - VALUE RECEIVER ===")
	
	err := validateUser()
	
	// ✅ DEKLARASI: var target ValidationError (pakai nilai karena receiver nilai)
	var valErr ValidationError
	
	if errors.As(err, &valErr) {
		fmt.Println("✅ Ditemukan ValidationError:")
		fmt.Printf("   Field: %s\n", valErr.Field)
		fmt.Printf("   Message: %s\n", valErr.Message)
	}
}

// ----------------------------------------------------------------------------
// Contoh 3: Real world - PathError dari os.Open
// ----------------------------------------------------------------------------
func contohPathError() {
	fmt.Println("\n=== CONTOH errors.As() - fs.PathError ===")
	
	_, err := os.Open("file_tidak_ada.txt")
	if err != nil {
		// fs.PathError adalah struct dengan pointer receiver
		// Jadi deklarasi: var pathErr *fs.PathError
		var pathErr *fs.PathError
		
		if errors.As(err, &pathErr) {
			fmt.Println("✅ Ditemukan PathError:")
			fmt.Printf("   Path: %s\n", pathErr.Path)
			fmt.Printf("   Op: %s\n", pathErr.Op)
			fmt.Printf("   Err: %v\n", pathErr.Err)
		}
	}
}

// ============================================================================
//                    CHEAT SHEET - Cara Cepat Ingat!
// ============================================================================
//
// errors.Is() - "Apakah error ini adalah X?"
// ┌─────────────────────────────────────────────────────────────┐
// │ Gunakan ketika:                                             │
// │ • Cek sentinel error (var ErrNotFound = errors.New(...))    │
// │ • Cek error spesifik (fs.ErrNotExist, sql.ErrNoRows, dll)   │
// │                                                              │
// │ Sintaks:                                                     │
// │   if errors.Is(err, ErrNotFound) { ... }                    │
// └─────────────────────────────────────────────────────────────┘
//
// errors.As() - "Apakah ada error bertipe X? Kalau ada, ambil!"
// ┌─────────────────────────────────────────────────────────────┐
// │ Gunakan ketika:                                             │
// │ • Ingin akses field dari custom error                       │
// │ • Ingin tahu detail error (status code, path, dll)          │
// │                                                              │
// │ Sintaks:                                                     │
// │   var myErr *MyError  // ⭐ pakai pointer (99% kasus)       │
// │   if errors.As(err, &myErr) {                               │
// │       fmt.Println(myErr.StatusCode)                         │
// │   }                                                          │
// │                                                              │
// │ ATURAN: Lihat receiver method Error():                      │
// │   • func (e *MyError) Error() → var x *MyError              │
// │   • func (e MyError) Error()  → var x MyError               │
// └─────────────────────────────────────────────────────────────┘

// ============================================================================
//                         KESALAHAN UMUM
// ============================================================================

func contohKesalahanUmum() {
	fmt.Println("\n=== KESALAHAN UMUM ===")
	
	err := queryDatabase()
	
	// ❌ KESALAHAN 1: Lupa pakai pointer di deklarasi (kalau receiver pointer)
	// var dbErr DatabaseError  // SALAH!
	// if errors.As(err, &dbErr) { ... }  // Tidak akan match!
	
	// ✅ BENAR:
	var dbErr *DatabaseError  // Pakai pointer
	if errors.As(err, &dbErr) {
		fmt.Println("✅ Cara benar!")
	}
	
	// ❌ KESALAHAN 2: Pakai errors.Is untuk custom error type
	// if errors.Is(err, &DatabaseError{}) { ... }  // SALAH! Ini bukan cara kerja errors.Is
	
	// ✅ BENAR: Pakai errors.As untuk custom error type
	var dbErr2 *DatabaseError
	if errors.As(err, &dbErr2) {
		fmt.Println("✅ Cara benar untuk custom error!")
	}
}

// ============================================================================
//                    DECISION TREE - Pilih Yang Mana?
// ============================================================================
//
//                      Mau ngecek error?
//                            |
//              ┌─────────────┴─────────────┐
//              |                           |
//    Cek error spesifik?           Ambil detail error?
//    (sentinel error)               (custom error fields)
//              |                           |
//       errors.Is()                  errors.As()
//              |                           |
//   if errors.Is(err,           var myErr *MyError
//      ErrNotFound)             if errors.As(err, &myErr)
//
// ============================================================================

func main() {
	contohErrorsIs()
	contohCheckFile()
	contohErrorsAsPointer()
	contohErrorsAsValue()
	contohPathError()
	contohKesalahanUmum()
	
	fmt.Println("\n=== SELESAI ===")
	fmt.Println("💡 Tips: Simpan file ini untuk referensi di masa depan!")
}

// ============================================================================
//                    TEMPLATE UNTUK COPY-PASTE
// ============================================================================

// Template 1: Bikin custom error (99% pakai cara ini)
/*
type MyError struct {
	Message string
	Code    int
}

func (e *MyError) Error() string {  // ⭐ pointer receiver
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

func someFunction() error {
	return &MyError{Message: "something failed", Code: 500}  // ⭐ return pointer
}

// Cara pakai:
func main() {
	err := someFunction()
	var myErr *MyError  // ⭐ deklarasi pointer
	if errors.As(err, &myErr) {
		fmt.Println(myErr.Code, myErr.Message)
	}
}
*/

// Template 2: Cek sentinel error
/*
var ErrNotFound = errors.New("not found")

func someFunction() error {
	return fmt.Errorf("failed to find data: %w", ErrNotFound)
}

// Cara pakai:
func main() {
	err := someFunction()
	if errors.Is(err, ErrNotFound) {
		fmt.Println("Data tidak ditemukan")
	}
}
*/