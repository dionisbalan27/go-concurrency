// ============================================================
//  MODUL 05 — SELECT
// ============================================================
//
//  APA ITU SELECT?
//  select mirip switch, tapi khusus untuk operasi channel.
//  Ia menunggu SALAH SATU case yang siap, lalu menjalankannya.
//  Kalau beberapa case siap di saat bersamaan, Go memilih SECARA ACAK.
//
//  SYNTAX:
//
//    select {
//    case v := <-ch1:
//        // ch1 siap diterima
//    case ch2 <- data:
//        // ch2 siap dikirim
//    case <-time.After(1 * time.Second):
//        // tidak ada channel yang siap dalam 1 detik → timeout
//    default:
//        // tidak ada channel yang siap saat ini → non-blocking
//    }
//
//  4 POLA DI FILE INI:
//
//  Pola 1 — Pilih yang lebih cepat:
//    Dua goroutine berjalan, satu lebih lambat dari yang lain.
//    select mengeksekusi case dari channel yang siap PERTAMA.
//    Case lainnya diabaikan (goroutinenya tetap jalan, tapi kita tidak baca).
//
//  Pola 2 — Non-blocking dengan default:
//    Tanpa default → select BLOKIR sampai salah satu channel siap.
//    Dengan default → select langsung ke default kalau tidak ada yang siap.
//    Berguna untuk "coba baca channel, kalau kosong lanjut saja".
//
//  Pola 3 — Timeout:
//    time.After(d) mengembalikan <-chan Time yang mengirim nilai
//    setelah durasi d. Dipadukan select, ini menjadi timeout elegan:
//
//      select {
//      case hasil := <-operasiLambat:
//          // berhasil dalam batas waktu
//      case <-time.After(500 * time.Millisecond):
//          // timeout! operasi terlalu lambat
//      }
//
//  Pola 4 — Select dalam loop (Fan-In):
//    Baca dari dua channel bergantian. select memilih mana yang
//    punya data lebih dulu. Inilah dasar dari Fan-In pattern
//    (menggabungkan banyak sumber ke satu consumer).
//
//  CATATAN PENTING:
//  select hanya mengevaluasi satu case per eksekusi. Kalau butuh
//  baca semua channel berkali-kali, bungkus select dalam for loop.
//
//  JALANKAN:  go run ./05_select/
// ============================================================

package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("=== BELAJAR SELECT ===")
	fmt.Println()

	// --- Contoh 1: Pilih channel yang siap pertama ---
	fmt.Println("-- Contoh 1: Select dasar --")
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(200 * time.Millisecond)
		ch1 <- "dari ch1"
	}()
	go func() {
		time.Sleep(100 * time.Millisecond)
		ch2 <- "dari ch2"
	}()

	// ch2 lebih cepat, jadi case ch2 yang terpilih
	select {
	case pesan1 := <-ch1:
		fmt.Println("Terima:", pesan1)
	case pesan2 := <-ch2:
		fmt.Println("Terima:", pesan2)
	}

	// --- Contoh 2: Select dengan default (non-blocking) ---
	fmt.Println()
	fmt.Println("-- Contoh 2: Default case (non-blocking) --")
	chKosong := make(chan int)

	select {
	case v := <-chKosong:
		fmt.Println("Terima:", v)
	default:
		fmt.Println("Tidak ada data, lanjut (non-blocking)!")
	}

	// --- Contoh 3: Timeout dengan select ---
	fmt.Println()
	fmt.Println("-- Contoh 3: Timeout --")
	chLambat := make(chan string)

	go func() {
		time.Sleep(2 * time.Second)
		chLambat <- "respon sangat lambat"
	}()

	select {
	case respon := <-chLambat:
		fmt.Println("Terima:", respon)
	case <-time.After(500 * time.Millisecond):
		fmt.Println("Timeout! Goroutine terlalu lama.")
	}

	// --- Contoh 4: Select dalam loop (fan-in pattern) ---
	fmt.Println()
	fmt.Println("-- Contoh 4: Fan-in dengan select --")

	genAngka := func(start, count int) <-chan int {
		ch := make(chan int)
		go func() {
			for i := start; i < start+count; i++ {
				ch <- i
				time.Sleep(50 * time.Millisecond)
			}
			close(ch)
		}()
		return ch
	}

	chA := genAngka(1, 3)
	chB := genAngka(100, 3)

	for range 6 {
		select {
		case v, ok := <-chA:
			if ok {
				fmt.Println("Dari A:", v)
			}
		case v, ok := <-chB:
			if ok {
				fmt.Println("Dari B:", v)
			}
		}
	}
}
