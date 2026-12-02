package main

import "fmt"

func main() {
	fmt.Println("hello world, baru belajar golang")

	//cara clasik: sebutkan tipe datanya 
	var name string = "bilkis"
	var umur int = 18
	//golang juga bisa otomatis menebak tipe datanya (type inference)
	tahun := 2026
	negara := "indonesia"
	kota := "malang" +","+ " jawa timur, \n " + negara 

	fmt.Println("nama saya ", name)
	fmt.Println("wow" + "       wiw")
	fmt.Println("umur saya ", umur)
	fmt.Println("asal kota saya ", kota)
	fmt.Println("saya belajar golang tahun ", tahun)

	//deklarasi variabel constant 
	const pi = 3.14
	const appName = "golang"

	// jika di ubah -> eror 
	// appName = "gnalog"   

	fmt.Println("pi :", pi)
	fmt.Println("app name :", appName)
	
	// deklarasi variabel boolean
	var isRaining bool = true
	var isSunny bool = false
	isLoggedIn := true
	hasPermission := false

	fmt.Println("apakah hujan?", isRaining)
	fmt.Println("apakah cerah?", isSunny)
	fmt.Println("apakah login?", isLoggedIn)
	fmt.Println("apakah punya akses?", hasPermission)
	fmt.Println(isLoggedIn != hasPermission)

}
