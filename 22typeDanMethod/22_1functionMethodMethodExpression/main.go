package main

import "fmt"

// method menempel pada suatu tipe, sedangkan kalau function berdiri sendiri

// method bisa digunakan sebagai function jika punya signature yang sama dengan tipe fungsi yang diminta

// Sama seperti fungsi, method dapat disimpan dalam variabel dan dikirimkan ke bagian lain dalam kode

// method ekspression Cara Kerja: Anda menyimpan method langsung dari tipe datanya (misal: Tipe.NamaMethod) ke dalam variabel.

// Argumen Pertama: Saat memanggil variabel tersebut, argumen pertama yang harus dimasukkan adalah receiver-nya (objek yang akan diolah).

// Contoh: * f1 := Person.GetDetails; f1(p) → di mana p adalah objek dari tipe Person.

// f2 := Rectangle.SetLength; f2(r, 1) → di mana r adalah objek Rectangle dan 1 adalah parameter panjangnya.

// tipe calculator
type calculator struct{
}
func (calc *calculator) Add(a, b int) int{
	return a + b
}
func AddFunction(a, b int)int{
	return a + b
}
func aritmatikaOperation(f func(int, int) int, a, b int) int{
	return f(a, b)
}

// tipe printer
type printer struct{
}
func (printer *printer) print(kalimat string){
	fmt.Println(kalimat)
}

// tipe people
type people struct{
	name string
	age int
}

// jangan lupa best practice, karena ada method pake pointer receiver, ini harusnya juga pakai pointer receiver, tapi karena untuk contoh, jadi abaikan
func (orang people) dataDiri() string{
	return fmt.Sprintf("saya memiliki nama %s dengan umur %d", orang.name, orang.age)
}

func (orang *people) setName(newName string){
	orang.name = newName
}



func main(){
	// dalam hal ini bisa dilakukan 
	fmt.Println(aritmatikaOperation(AddFunction, 10, 12))

	// selain itu bisa juga dilakukan dengan method dari tipe calculator
	c := calculator{}
	fmt.Println(aritmatikaOperation(c.Add, 12, 32))

	// dalam hal ini method disimpan sebagai variabel
	printerKu := printer{}
	printFunction := printerKu.print
	printFunction("uji coba saja ini")

	// bedakan dengan contoh sebelumnya, ekspression method ini tuh tidak bekerja ke variabel bertipe struct, tapi langsung ke structnya
	perkenalan := people.dataDiri
	orangX := people{"X", 12}
	fmt.Println(perkenalan(orangX))

	// kasus method pointer receiver dan ada parameter
	ubahNama := (*people).setName
	ubahNama(&orangX, "Doni")
	fmt.Println(perkenalan(orangX))

}