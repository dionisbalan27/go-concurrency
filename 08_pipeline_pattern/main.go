// ============================================================
//  MODUL 08 — PIPELINE PATTERN
// ============================================================
//
//  APA ITU PIPELINE?
//  Pipeline adalah cara menyusun goroutine seperti "ban berjalan pabrik"
//  — setiap goroutine punya satu tugas, output satu menjadi input berikutnya.
//  Mirip Unix pipe:  cat file | grep keyword | sort | uniq | wc -l
//
//  STRUKTUR:
//    Generator ──ch──► Stage1 ──ch──► Stage2 ──ch──► Consumer
//
//  ANATOMI SATU STAGE:
//  Setiap stage mengikuti pola yang konsisten:
//
//    func namaStage(in <-chan int) <-chan int {
//        out := make(chan int)
//        go func() {
//            for n := range in {    // 1. baca dari input channel
//                out <- proses(n)   // 2. proses dan kirim ke output
//            }
//            close(out)             // 3. tutup output saat input habis
//        }()
//        return out                 // 4. kembalikan channel output
//    }
//
//  Dengan pola ini, stage bisa dirangkai dengan mudah:
//
//    angka    := generate(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
//    dikuadrat := kuadrat(angka)
//    genap    := filterGenap(dikuadrat)
//    // atau ringkas: filterGenap(kuadrat(generate(1..10)))
//
//  KEUNGGULAN PIPELINE:
//  → Setiap stage berjalan BERSAMAAN (concurrent) — goroutine generate
//    sudah kirim data baru sementara goroutine kuadrat masih proses
//    data sebelumnya. Ini seperti assembly line.
//  → Mudah ditambah, dihapus, atau diganti stage tanpa ubah yang lain.
//  → Memory efisien — data mengalir satu per satu, tidak perlu simpan
//    semua data di memori sekaligus.
//
//  FAN-OUT:
//  Satu channel dibagi ke banyak goroutine pemroses.
//  Semua worker "rebutan" mengambil item dari channel yang sama.
//
//    sumber ──► worker1
//    sumber ──► worker2   (semua baca dari channel yang sama)
//    sumber ──► worker3
//
//  Berguna saat satu stage lambat — parallelkan dengan banyak worker.
//
//  FAN-IN (MERGE):
//  Banyak channel digabungkan menjadi satu channel output.
//
//    source1 ──►┐
//    source2 ──►├──► merged ──► consumer
//    source3 ──►┘
//
//  Implementasinya: satu goroutine per input channel, semuanya
//  menulis ke satu output channel yang sama.
//
//  FAN-OUT + FAN-IN = PARALLEL PROCESSING PATTERN:
//  Bagi pekerjaan ke banyak worker (fan-out), kumpulkan hasilnya (fan-in).
//
//  JALANKAN:  go run ./08_pipeline_pattern/
// ============================================================

package main

import (
	"fmt"
	"math"
)

// Stage 1: generate angka
func generate(angka ...int) <-chan int {
	out := make(chan int)
	go func() {
		for _, n := range angka {
			out <- n
		}
		close(out)
	}()
	return out
}

// Stage 2: kuadratkan setiap angka
func kuadrat(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		for n := range in {
			out <- n * n
		}
		close(out)
	}()
	return out
}

// Stage 3: filter — hanya lewatkan angka genap
func filterGenap(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		for n := range in {
			if n%2 == 0 {
				out <- n
			}
		}
		close(out)
	}()
	return out
}

// Fan-Out: satu input channel, banyak goroutine pemroses
func fanOut(in <-chan int, jumlah int) []<-chan int {
	hasil := make([]<-chan int, jumlah)
	for i := 0; i < jumlah; i++ {
		hasil[i] = kuadrat(in) // setiap worker baca dari channel yang sama
	}
	return hasil
}

// Fan-In (Merge): gabungkan banyak channel menjadi satu
func merge(channels ...<-chan int) <-chan int {
	out := make(chan int)
	selesai := make(chan struct{})

	kirim := func(ch <-chan int) {
		for v := range ch {
			out <- v
		}
		selesai <- struct{}{}
	}

	for _, ch := range channels {
		go kirim(ch)
	}

	go func() {
		for range channels {
			<-selesai
		}
		close(out)
	}()

	return out
}

func main() {
	fmt.Println("=== BELAJAR PIPELINE PATTERN ===")
	fmt.Println()

	// --- Pipeline sederhana ---
	fmt.Println("-- Pipeline: generate -> kuadrat -> filterGenap --")
	angka := generate(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
	dikuadrat := kuadrat(angka)
	genap := filterGenap(dikuadrat)

	for v := range genap {
		fmt.Printf("  %v (akar: %.0f)\n", v, math.Sqrt(float64(v)))
	}

	// --- Fan-Out & Fan-In ---
	fmt.Println()
	fmt.Println("-- Fan-Out & Fan-In (parallel processing) --")
	sumber := generate(1, 2, 3, 4, 5, 6)

	// bagi ke 3 worker
	w1 := kuadrat(sumber)
	_ = w1 // demo: biasanya merge beberapa worker

	sumber2 := generate(10, 20, 30)
	sumber3 := generate(100, 200, 300)

	// gabungkan hasil dari beberapa stage
	gabungan := merge(
		kuadrat(sumber2),
		kuadrat(sumber3),
	)

	fmt.Println("Hasil gabungan kuadrat:")
	for v := range gabungan {
		fmt.Println(" ", v)
	}
}
