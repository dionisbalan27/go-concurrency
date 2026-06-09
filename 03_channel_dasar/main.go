// ============================================================
//  MODUL 03 — CHANNEL DASAR
// ============================================================
//
//  APA ITU CHANNEL?
//  Channel adalah "pipa" untuk komunikasi antar goroutine.
//  Filosofi Go: "Don't communicate by sharing memory,
//               share memory by communicating."
//
//  Artinya: daripada beberapa goroutine mengakses variabel yang sama
//  (yang rawan race condition), lebih baik kirim data lewat channel.
//
//  SYNTAX DASAR:
//
//    ch := make(chan TipeData)   // buat channel baru (unbuffered)
//    ch <- nilai                // KIRIM nilai ke channel
//    nilai := <-ch              // TERIMA nilai dari channel
//
//  SIFAT TERPENTING — BLOCKING:
//  Unbuffered channel MEMBLOKIR kedua pihak sampai keduanya siap:
//
//    Pengirim (ch <- data) → BERHENTI sampai ada yang terima
//    Penerima (<-ch)       → BERHENTI sampai ada yang kirim
//
//  Ini adalah sinkronisasi otomatis — channel memaksa pengirim
//  dan penerima "bertemu" di titik yang sama.
//
//  VISUALISASI:
//
//    Goroutine A              Goroutine B
//    -----------              -----------
//    ... kerja ...
//    ch <- hasil   ──────►   hasil := <-ch
//    (A menunggu)             (B terima, A lanjut)
//
//  3 POLA DI FILE INI:
//
//  Pola 1 — Kirim hasil kerja:
//    Goroutine menghitung, kirim hasil ke channel, main ambil hasilnya.
//
//  Pola 2 — Sinyal selesai:
//    Channel bertipe bool/struct{} dipakai hanya sebagai sinyal,
//    bukan untuk membawa data. Mirip WaitGroup tapi untuk satu goroutine.
//
//  Pola 3 — Arah channel (directional):
//    chan<- T   →  write-only (hanya bisa kirim)
//    <-chan T   →  read-only  (hanya bisa terima)
//    chan T     →  dua arah   (bisa kirim dan terima)
//
//    Kenapa perlu arah? Untuk kejelasan dan keamanan — compiler
//    akan error kalau fungsi pengirim tiba-tiba coba baca channel.
//
//  JALANKAN:  go run ./03_channel_dasar/
// ============================================================

package main

import "fmt"

func penjumlahan(a, b int, hasil chan int) {
	hasil <- a + b // kirim hasil ke channel
}

func main() {
	fmt.Println("=== BELAJAR CHANNEL DASAR ===")
	fmt.Println()

	// --- Contoh 1: Channel sederhana ---
	fmt.Println("-- Contoh 1: Kirim & Terima --")
	ch := make(chan int)

	go penjumlahan(10, 20, ch)

	hasil := <-ch // tunggu dan terima nilai dari goroutine
	fmt.Println("Hasil penjumlahan:", hasil)

	// --- Contoh 2: Channel sebagai sinkronisasi ---
	fmt.Println()
	fmt.Println("-- Contoh 2: Channel sebagai sinyal selesai --")

	selesai := make(chan bool)

	go func() {
		fmt.Println("Goroutine: sedang bekerja...")
		fmt.Println("Goroutine: selesai!")
		selesai <- true // kirim sinyal selesai
	}()

	<-selesai // tunggu sinyal dari goroutine
	fmt.Println("Main: goroutine sudah selesai, lanjut.")

	// --- Contoh 3: Arah channel (directional) ---
	fmt.Println()
	fmt.Println("-- Contoh 3: Arah channel --")

	pengirim := func(ch chan<- string) { // chan<- hanya bisa KIRIM
		ch <- "halo dari pengirim"
	}

	penerima := func(ch <-chan string) string { // <-chan hanya bisa TERIMA
		return <-ch
	}

	chPesan := make(chan string)
	go pengirim(chPesan)
	pesan := penerima(chPesan)
	fmt.Println("Pesan diterima:", pesan)
}
