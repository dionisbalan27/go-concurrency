// ============================================================
//  MODUL 10 — ERRGROUP & SEMAPHORE
// ============================================================
//
//  ── BAGIAN 1: ERRGROUP ──────────────────────────────────────
//
//  MASALAH DENGAN WAITGROUP BIASA:
//  WaitGroup hanya menunggu goroutine selesai, tapi tidak bisa
//  mengumpulkan error dari goroutine. Kalau goroutine gagal,
//  kita tidak tahu dari main().
//
//  SOLUSI: ErrGroup
//  ErrGroup adalah WaitGroup yang bisa mengumpulkan error.
//  Di dunia nyata, pakai: golang.org/x/sync/errgroup
//  Di file ini kita implementasi manual agar tidak perlu dependency.
//
//  CARA KERJA ERRGROUP:
//
//    var eg ErrGroup
//
//    eg.Go(func() error {    // jalankan goroutine
//        // ... kerja ...
//        return fmt.Errorf("gagal")   // error dikumpulkan otomatis
//    })
//
//    if err := eg.Wait(); err != nil {   // tunggu semua, dapat semua error
//        fmt.Println(err)
//    }
//
//  Di balik layar ErrGroup menyimpan []error yang diproteksi Mutex
//  karena banyak goroutine mungkin gagal bersamaan.
//  errors.Join() menggabungkan semua error menjadi satu.
//
//  GOLANG.ORG/X/SYNC/ERRGROUP (versi resmi):
//  Selain mengumpulkan error, versi resminya juga support Context —
//  kalau satu goroutine gagal, semua goroutine lainnya otomatis di-cancel.
//
//  ── BAGIAN 2: SEMAPHORE ─────────────────────────────────────
//
//  APA ITU SEMAPHORE?
//  Semaphore membatasi berapa goroutine yang BOLEH BERJALAN BERSAMAAN.
//  Berbeda dari Mutex (hanya 1 goroutine), Semaphore izinkan N goroutine.
//
//  IMPLEMENTASI DENGAN BUFFERED CHANNEL:
//  Ini adalah salah satu trik paling elegan di Go:
//
//    type Semaphore chan struct{}
//
//    Acquire() → kirim ke channel  → kalau sudah N isi, BLOKIR
//    Release() → baca dari channel → bebaskan satu slot
//
//  Cara kerjanya:
//    Channel kapasitas 3 = maksimal 3 goroutine bersamaan
//    Goroutine ke-4 yang Acquire() akan BLOKIR sampai ada yang Release()
//
//  KAPAN PAKAI SEMAPHORE?
//  → Batasi koneksi ke database (misal: max 10 koneksi bersamaan)
//  → Rate limiting ke API eksternal (misal: max 5 request/detik)
//  → Batasi operasi I/O berat agar tidak overwhelm sistem
//
//  PERBANDINGAN ALAT SINKRONISASI:
//
//    WaitGroup  → tunggu N goroutine selesai (tanpa batasan bersamaan)
//    Mutex      → hanya 1 goroutine boleh masuk critical section
//    RWMutex    → banyak reader ATAU 1 writer
//    Semaphore  → tepat N goroutine boleh berjalan bersamaan
//    ErrGroup   → WaitGroup + kumpulkan error dari goroutine
//
//  JALANKAN:  go run ./10_errgroup_semaphore/
// ============================================================

package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type ErrGroup struct {
	wg   sync.WaitGroup
	mu   sync.Mutex
	errs []error
}

func (eg *ErrGroup) Go(fn func() error) {
	eg.wg.Add(1)
	go func() {
		defer eg.wg.Done()
		if err := fn(); err != nil {
			eg.mu.Lock()
			eg.errs = append(eg.errs, err)
			eg.mu.Unlock()
		}
	}()
}

func (eg *ErrGroup) Wait() error {
	eg.wg.Wait()
	if len(eg.errs) > 0 {
		return errors.Join(eg.errs...)
	}
	return nil
}

// ===== BAGIAN 2: Semaphore =====
// Semaphore membatasi jumlah goroutine yang berjalan bersamaan.
// Implementasi dengan buffered channel.

type Semaphore chan struct{}

func NewSemaphore(kapasitas int) Semaphore {
	return make(Semaphore, kapasitas)
}

func (s Semaphore) Acquire() { s <- struct{}{} } // blokir jika penuh
func (s Semaphore) Release() { <-s }              // bebaskan slot

func main() {
	fmt.Println("=== BELAJAR ERRGROUP & SEMAPHORE ===")
	fmt.Println()

	// --- ErrGroup ---
	fmt.Println("-- ErrGroup: goroutine dengan error handling --")
	var eg ErrGroup

	tugasTugasnya := []struct {
		nama  string
		gagal bool
	}{
		{"fetch user", false},
		{"fetch produk", true},  // ini akan gagal
		{"fetch order", false},
		{"fetch payment", true}, // ini juga gagal
	}

	for _, t := range tugasTugasnya {
		tugas := t
		eg.Go(func() error {
			time.Sleep(100 * time.Millisecond)
			if tugas.gagal {
				return fmt.Errorf("tugas '%s' gagal", tugas.nama)
			}
			fmt.Printf("  Tugas '%s' berhasil\n", tugas.nama)
			return nil
		})
	}

	if err := eg.Wait(); err != nil {
		fmt.Println("Ada error:", err)
	}

	// --- Semaphore ---
	fmt.Println()
	fmt.Println("-- Semaphore: batasi goroutine bersamaan (max 3) --")

	sem := NewSemaphore(3) // maksimal 3 goroutine berjalan bersamaan
	var wg sync.WaitGroup

	for i := 1; i <= 8; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			sem.Acquire()
			defer sem.Release()

			fmt.Printf("  Goroutine %d: mulai (slot terpakai: %d/3)\n", id, len(sem))
			time.Sleep(300 * time.Millisecond)
			fmt.Printf("  Goroutine %d: selesai\n", id)
		}(i)
	}

	wg.Wait()
	fmt.Println("Semua selesai!")
}
