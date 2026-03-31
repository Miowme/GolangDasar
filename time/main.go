package main

import (
	"fmt"
	"time"
)

func convertToZone(t time.Time, zone string) time.Time {
	loc, err := time.LoadLocation(zone)
	if err != nil {
		fmt.Println("Error di lokasi: ", err)
		return t
	}
	return t.In(loc)
}

func main() {
	//1. Ambil waktu saat ini dalam format UTC
	nowUTC := time.Now().UTC()
	//Menyimpan waktu UTC ke database baru konversi ke waktu yang dipahami user
	fmt.Println("Waktu UTC: ", nowUTC)

	//2. Konversi waktu ke zona lokal
	jakartaTime := convertToZone(nowUTC, "Asia/Jakarta")
	fmt.Println("Waktu Jakarta: ", jakartaTime)

	//3. Konversi ke zona waktu lain yang menggunakan DST misalnya NewYork
	newYorkTime := convertToZone(nowUTC, "America/New_York")
	fmt.Println("Waktu New York: ", newYorkTime)

	//4. Disimpan dalam format UTC ke database
	fmt.Println("Disimpan ke database(UTC): ", nowUTC)
}
