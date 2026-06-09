// ============================================================
//  MODUL 04 — BUFFERED CHANNEL
// ============================================================
//
//  APA BEDANYA DENGAN UNBUFFERED?
//
//  Unbuffered channel:   make(chan int)
//    → Pengirim BLOKIR sampai ada penerima
//    → Penerima BLOKIR sampai ada pengirim
//    → Keduanya harus "hadir" bersamaan
//
//  Buffered channel:     make(chan int, 3)
//    → Punya antrian internal berkapasitas N
//    → Pengirim TIDAK blokir selama antrian belum penuh
//    → Penerima TIDAK blokir selama antrian tidak kosong
//
//  VISUALISASI:
//
//  Unbuffered:
//    Pengirim ──── [ ] ──── Penerima   (harus ada penerima dulu)
//
//  Buffered(3):
//    Pengirim ──── [10|20|30] ──── Penerima   (bisa simpan 3 item)
//
//  KAPAN PAKAI MASING-MASING?
//
//  Unbuffered → saat butuh sinkronisasi ketat (pengirim tahu
//               pesannya sudah diterima sebelum lanjut)
//
//  Buffered   → saat pengirim dan penerima punya kecepatan berbeda,
//               atau untuk menghindari goroutine saling menunggu
//
//  ATURAN CLOSE():
//
//  1. Hanya PENGIRIM yang boleh menutup channel.
//     Kalau penerima yang menutup, pengirim akan panic saat kirim.
//
//  2. WAJIB close() jika menggunakan "for range" pada channel,
//     karena range tidak tahu kapan harus berhenti selain dari close().
//
//  3. Kirim ke channel yang sudah di-close → PANIC.
//     Terima dari channel yang sudah di-close dan kosong → zero value.
//
//  CEK STATUS CHANNEL:
//
//    nilai, ok := <-ch
//    // ok = true  → channel masih terbuka, nilai valid
//    // ok = false → channel sudah di-close dan kosong
//
//  DEADLOCK:
//  Kalau semua goroutine sedang menunggu dan tidak ada yang bisa maju,
//  Go runtime mendeteksinya dan langsung panic dengan pesan:
//  "fatal error: all goroutines are asleep - deadlock!"
//
//  JALANKAN:  go run ./04_buffered_channel/
// ============================================================

package main

import "fmt"

func main() {
	fmt.Println("=== BELAJAR BUFFERED CHANNEL ===")
	fmt.Println()

	// --- Unbuffered vs Buffered ---
	fmt.Println("-- Unbuffered: pengirim blokir sampai ada penerima --")
	// ch := make(chan int) // jika uncomment tanpa goroutine -> DEADLOCK!

	fmt.Println()
	fmt.Println("-- Buffered channel kapasitas 3 --")
	chBuf := make(chan int, 3)

	// Bisa kirim 3 nilai tanpa goroutine (tidak blokir karena buffer kosong)
	chBuf <- 10
	chBuf <- 20
	chBuf <- 30
	fmt.Println("Berhasil kirim 3 nilai tanpa goroutine")

	// Baca semua nilai
	fmt.Println(<-chBuf) // 10
	fmt.Println(<-chBuf) // 20
	fmt.Println(<-chBuf) // 30

	// --- Range dan Close ---
	fmt.Println()
	fmt.Println("-- Range & Close channel --")

	angka := make(chan int, 5)

	go func() {
		for i := 1; i <= 5; i++ {
			angka <- i
		}
		close(angka) // WAJIB close jika menggunakan range, agar loop berhenti
	}()

	// range pada channel baca sampai channel di-close
	for v := range angka {
		fmt.Println("Terima:", v)
	}

	// --- Cek apakah channel sudah ditutup ---
	fmt.Println()
	fmt.Println("-- Cek status channel dengan dua return value --")
	chStatus := make(chan string, 1)
	chStatus <- "data"
	close(chStatus)

	nilai, ok := <-chStatus
	fmt.Printf("nilai=%q, channel masih terbuka=%v\n", nilai, ok)

	nilai2, ok2 := <-chStatus // channel sudah ditutup dan kosong
	fmt.Printf("nilai=%q, channel masih terbuka=%v\n", nilai2, ok2)
}
