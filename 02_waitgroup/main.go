// ============================================================
//  MODUL 02 — SYNC.WAITGROUP
// ============================================================
//
//  MASALAH DARI MODUL 01:
//  time.Sleep(700ms) adalah cara buruk menunggu goroutine karena:
//    - Kita harus menebak berapa lama goroutine butuh waktu
//    - Kalau goroutine lebih lambat dari Sleep, tetap ada yang hilang
//    - Kalau goroutine lebih cepat, kita buang waktu menunggu sia-sia
//
//  SOLUSI: sync.WaitGroup
//  WaitGroup bekerja seperti COUNTER:
//
//    wg.Add(n)  → tambah counter sebesar n ("ada n goroutine akan jalan")
//    wg.Done()  → kurangi counter 1 ("satu goroutine selesai")
//    wg.Wait()  → BLOKIR sampai counter = 0 ("tunggu semua selesai")
//
//  VISUALISASI:
//
//    wg.Add(3)     → counter = 3
//    go kerja(1)   → goroutine 1 mulai
//    go kerja(2)   → goroutine 2 mulai
//    go kerja(3)   → goroutine 3 mulai
//    wg.Wait()     → main berhenti di sini...
//
//    goroutine 2 selesai → wg.Done() → counter = 2
//    goroutine 1 selesai → wg.Done() → counter = 1
//    goroutine 3 selesai → wg.Done() → counter = 0 → main lanjut!
//
//  DUA ATURAN PENTING:
//
//  1. Selalu kirim POINTER ke WaitGroup (&wg), bukan value (wg).
//     Kalau dikirim sebagai value, setiap goroutine dapat salinan
//     WaitGroup sendiri — Done() tidak mempengaruhi WaitGroup di main.
//
//  2. Selalu gunakan "defer wg.Done()" di awal goroutine.
//     "defer" menjamin Done() tetap dipanggil walau goroutine panic
//     di tengah jalan. Tanpa ini, kalau ada goroutine crash,
//     wg.Wait() di main akan menunggu selamanya (program hang).
//
//  JALANKAN:  go run ./02_waitgroup/
// ============================================================

package main

import (
	"fmt"
	"sync"
	"time"
)

func kerja(id int, wg *sync.WaitGroup) {
	defer wg.Done() // pastikan Done() selalu dipanggil walau ada panic

	fmt.Printf("Worker %d: mulai\n", id)
	time.Sleep(time.Duration(id*100) * time.Millisecond)
	fmt.Printf("Worker %d: selesai\n", id)
}

func main() {
	fmt.Println("=== BELAJAR WAITGROUP ===")
	fmt.Println()

	var wg sync.WaitGroup

	jumlahWorker := 5
	wg.Add(jumlahWorker) // tambahkan counter sebesar jumlah goroutine

	for i := 1; i <= jumlahWorker; i++ {
		go kerja(i, &wg) // kirim pointer wg, bukan copy!
	}

	fmt.Println("Menunggu semua worker selesai...")
	wg.Wait() // program blokir di sini sampai semua goroutine Done()
	fmt.Println("Semua worker selesai!")
}
