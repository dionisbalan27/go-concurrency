// ============================================================
//  MODUL 09 — WORKER POOL
// ============================================================
//
//  MASALAH YANG DIPECAHKAN:
//  Kalau kita buat goroutine per request/job:
//
//    for _, req := range requests {
//        go proses(req)   // BAHAYA jika requests jutaan item!
//    }
//
//  Dengan 1 juta request, kita buat 1 juta goroutine sekaligus.
//  Walau goroutine ringan, ini tetap bisa menghabiskan memori dan
//  membebani scheduler. Ini disebut "goroutine explosion".
//
//  SOLUSI: Worker Pool
//  Jalankan hanya N goroutine tetap ("worker") yang terus aktif
//  mengambil job dari channel. Seberapa pun banyak job-nya,
//  hanya N goroutine yang berjalan bersamaan.
//
//  STRUKTUR:
//
//                   ┌──────────┐
//  job1 ──────────►│          │──► Worker 1 ──hasil──►┐
//  job2 ──────────►│   jobs   │──► Worker 2 ──hasil──►├──► results
//  job3 ──────────►│ channel  │──► Worker 3 ──hasil──►┘
//  ...             │(buffered)│      (N worker tetap)
//                   └──────────┘
//
//  ALUR PROGRAM (URUTAN PENTING!):
//
//  1. Jalankan N worker terlebih dahulu
//     Worker langsung aktif menunggu job dari channel.
//
//  2. Kirim semua job ke channel
//     Kalau channel penuh (buffered), pengirim akan blokir sampai
//     ada worker yang mengambil job.
//
//  3. close(jobs) setelah semua job terkirim
//     Ini sinyal ke worker: "tidak ada job baru lagi".
//     Worker yang sedang "for job := range jobs" akan keluar dari loop
//     secara otomatis saat channel kosong DAN sudah di-close.
//
//  4. Tunggu semua worker selesai LALU close(results)
//     Ini dibungkus goroutine terpisah karena kita tidak boleh
//     blokir di wg.Wait() sebelum membaca results (bisa deadlock
//     kalau results channel penuh).
//
//  5. Baca semua hasil dari results channel
//     "for r := range results" baca sampai results di-close.
//
//  KENAPA RESULTS DITUTUP DI GOROUTINE TERPISAH?
//  Kalau results channel sudah penuh (semua slot terpakai) dan tidak
//  ada yang membaca, worker akan BLOKIR saat kirim ke results.
//  Tapi kita juga blokir di wg.Wait() menunggu worker selesai.
//  Akibatnya: DEADLOCK. Solusinya — jalankan wg.Wait()+close(results)
//  di goroutine berbeda sehingga main bisa langsung baca results.
//
//  JALANKAN:  go run ./09_worker_pool/
// ============================================================

package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Job struct {
	ID    int
	Input int
}

type Result struct {
	JobID  int
	Output int
}

func worker(id int, jobs <-chan Job, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()

	for job := range jobs {
		// simulasi pekerjaan yang butuh waktu berbeda-beda
		durasi := time.Duration(rand.Intn(300)+100) * time.Millisecond
		time.Sleep(durasi)

		hasil := job.Input * job.Input
		fmt.Printf("  Worker %d: job #%d selesai (%dms)\n", id, job.ID, durasi.Milliseconds())
		results <- Result{JobID: job.ID, Output: hasil}
	}

	fmt.Printf("Worker %d: channel jobs kosong, berhenti.\n", id)
}

func main() {
	fmt.Println("=== BELAJAR WORKER POOL ===")
	fmt.Println()

	const (
		jumlahWorker = 3
		jumlahJob    = 10
	)

	jobs := make(chan Job, jumlahJob)
	results := make(chan Result, jumlahJob)
	var wg sync.WaitGroup

	// Jalankan N worker
	fmt.Printf("Menjalankan %d worker...\n", jumlahWorker)
	for i := 1; i <= jumlahWorker; i++ {
		wg.Add(1)
		go worker(i, jobs, results, &wg)
	}

	// Kirim semua job
	fmt.Printf("Mengirim %d job...\n\n", jumlahJob)
	for i := 1; i <= jumlahJob; i++ {
		jobs <- Job{ID: i, Input: i * 2}
	}
	close(jobs) // tutup channel setelah semua job terkirim

	// Tunggu semua worker selesai, lalu tutup results
	go func() {
		wg.Wait()
		close(results)
	}()

	// Kumpulkan hasil
	fmt.Println("\n--- Semua Hasil ---")
	for r := range results {
		fmt.Printf("  Job #%d -> output: %d\n", r.JobID, r.Output)
	}

	fmt.Println("\nSemua job selesai diproses!")
}
