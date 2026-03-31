package main

import "fmt"

func cleanup() {
	fmt.Println("Cleanup: menutup resource...")
}

func bacaConfig(namaFile string) {
	//defer selalu dipanggil meskipun ada panic
	defer cleanup()

	//recover diletakan dalam defer untuk menangkap panic
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Terjadi error: ", r)
		}
	}()

	if namaFile == "" {
		panic("Nama file konfigurasi tidak boleh kosong")
	}

	fmt.Println("Membaca konfigurasi dari", namaFile)
	//anggap berhasil mambaca
}
func main() {
	bacaConfig("")
	fmt.Println("Program tetap berjalan setelah panic")
}
