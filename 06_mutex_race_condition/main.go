// ============================================================
//  MODUL 06 — MUTEX & RACE CONDITION
// ============================================================
//
//  APA ITU RACE CONDITION?
//  Race condition adalah bug yang terjadi ketika dua atau lebih
//  goroutine mengakses dan MENGUBAH data yang sama secara bersamaan
//  tanpa sinkronisasi. Hasilnya tidak deterministik — kadang benar,
//  kadang salah, dan sangat sulit di-debug.
//
//  KENAPA counter++ BISA SALAH?
//  Kelihatannya satu operasi, tapi sebenarnya ADA 3 LANGKAH:
//
//    1. BACA nilai counter dari memori  (misal: 5)
//    2. TAMBAH 1                        (jadi: 6)
//    3. TULIS kembali ke memori         (counter = 6)
//
//  Kalau dua goroutine baca di waktu yang sama:
//
//    Goroutine A: baca counter = 5
//    Goroutine B: baca counter = 5   ← A belum tulis kembali!
//    Goroutine A: tulis counter = 6
//    Goroutine B: tulis counter = 6  ← increment B HILANG!
//
//  Padahal seharusnya hasilnya 7. Ini disebut "lost update".
//  Dengan 1000 goroutine, hasil counter bisa jauh di bawah 1000.
//
//  SOLUSI: sync.Mutex (Mutual Exclusion)
//  Mutex memastikan hanya SATU goroutine yang bisa mengeksekusi
//  bagian kode tertentu (disebut "critical section") dalam satu waktu.
//
//    mu.Lock()    → "kunci pintu" — goroutine lain BLOKIR di sini
//    counter++    → critical section, aman diakses sendirian
//    mu.Unlock()  → "buka pintu" — goroutine berikutnya boleh masuk
//
//  SYNC.RWMUTEX — Optimasi untuk banyak pembaca:
//  Kalau operasi tulis jarang tapi baca sering, Mutex biasa terlalu
//  ketat karena goroutine-goroutine yang hanya baca terpaksa antri
//  satu-satu padahal baca bersamaan sebenarnya AMAN.
//
//    RWMutex memisahkan izin:
//    mu.RLock()  / mu.RUnlock()  → baca: BANYAK goroutine boleh bersamaan
//    mu.Lock()   / mu.Unlock()   → tulis: HANYA SATU goroutine
//
//  Contoh kasus: in-memory cache yang dibaca ribuan kali per detik
//  tapi diupdate sesekali → RWMutex jauh lebih efisien dari Mutex biasa.
//
//  RACE DETECTOR BAWAAN GO:
//  Go punya alat deteksi race condition yang bisa diaktifkan saat run:
//
//    go run -race ./06_mutex_race_condition/
//    go test -race ./...
//
//  Race detector akan mencetak lokasi kode yang bermasalah.
//  SELALU gunakan ini saat development dan testing!
//
//  JALANKAN:  go run ./06_mutex_race_condition/
//  DENGAN RACE DETECTOR: go run -race ./06_mutex_race_condition/
// ============================================================

package main

import (
	"fmt"
	"sync"
)

// --- Tanpa Mutex: RACE CONDITION ---
func tanpaMutex() {
	var counter int
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter++ // BAHAYA: baca & tulis tidak atomic!
		}()
	}
	wg.Wait()
	fmt.Println("Tanpa mutex, hasil counter:", counter, "(seharusnya 1000, tapi sering salah!)")
}

// --- Dengan Mutex: AMAN ---
func denganMutex() {
	var counter int
	var mu sync.Mutex
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()   // kunci — goroutine lain harus tunggu
			counter++
			mu.Unlock() // buka kunci
		}()
	}
	wg.Wait()
	fmt.Println("Dengan mutex, hasil counter:", counter, "(selalu 1000)")
}

// --- RWMutex: lebih efisien untuk banyak pembaca ---
// RLock/RUnlock: bisa banyak goroutine baca bersamaan
// Lock/Unlock  : hanya satu goroutine yang boleh tulis
type Cache struct {
	mu   sync.RWMutex
	data map[string]string
}

func (c *Cache) Set(key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = value
}

func (c *Cache) Get(key string) (string, bool) {
	c.mu.RLock() // banyak goroutine boleh baca bersamaan
	defer c.mu.RUnlock()
	v, ok := c.data[key]
	return v, ok
}

func main() {
	fmt.Println("=== BELAJAR MUTEX & RACE CONDITION ===")
	fmt.Println()
	fmt.Println("Jalankan dengan: go run . -race  (untuk deteksi race condition)")
	fmt.Println()

	tanpaMutex()
	denganMutex()

	fmt.Println()
	fmt.Println("-- RWMutex pada Cache --")
	cache := &Cache{data: make(map[string]string)}

	var wg sync.WaitGroup

	// 1 goroutine tulis
	wg.Add(1)
	go func() {
		defer wg.Done()
		cache.Set("nama", "Budi")
		fmt.Println("Cache: set nama=Budi")
	}()

	wg.Wait()

	// 5 goroutine baca bersamaan
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			v, _ := cache.Get("nama")
			fmt.Printf("Cache: goroutine %d baca nama=%s\n", id, v)
		}(i)
	}
	wg.Wait()
}
