// ============================================================
//  MODUL 01 — GOROUTINE DASAR
// ============================================================
//
//  APA ITU GOROUTINE?
//  Goroutine adalah unit terkecil concurrency di Go.
//  Bayangkan seperti "thread ringan" yang dikelola oleh Go runtime,
//  bukan oleh sistem operasi. Karena ringan, Go bisa menjalankan
//  JUTAAN goroutine sekaligus dalam satu program.
//
//  CARA MEMBUAT GOROUTINE:
//  Cukup tambahkan keyword "go" sebelum pemanggilan fungsi:
//
//      go namaFungsi()        // goroutine dari fungsi biasa
//      go func() { ... }()   // goroutine dari fungsi anonim
//
//  APA YANG TERJADI?
//  Saat kita tulis "go f()", Go langsung kembali ke baris berikutnya
//  tanpa menunggu f() selesai. f() berjalan di "latar belakang"
//  secara bersamaan dengan kode setelahnya.
//
//  PERBANDINGAN:
//
//  Sequential (tanpa goroutine):
//      A-1, A-2, A-3, A-4, A-5  → B-1, B-2, B-3, B-4, B-5
//      (A harus selesai dulu baru B mulai)
//
//  Concurrent (dengan goroutine):
//      X-1, Y-1, X-2, Y-2, X-3, Y-3 ...
//      (X dan Y berjalan bersamaan, output bercampur)
//
//  ── KEGUNAAN GOROUTINE DI DUNIA NYATA ───────────────────────
//
//  1. MENANGANI BANYAK REQUEST SECARA BERSAMAAN (Web Server)
//     Setiap HTTP request yang masuk dijalankan di goroutine terpisah.
//     Server bisa melayani ribuan request bersamaan tanpa saling tunggu.
//     Contoh: Go's net/http otomatis buat goroutine per request.
//
//       http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
//           // ini sudah jalan di goroutine terpisah per request
//           queryDB()   // tidak menghalangi request lain
//       })
//
//  2. OPERASI I/O YANG LAMBAT (Database, File, Network)
//     I/O jauh lebih lambat dari CPU. Daripada CPU nganggur menunggu
//     respons database, goroutine lain bisa dikerjakan dulu.
//
//       go queryDatabase()    // tidak blokir
//       go callExternalAPI()  // berjalan bersamaan
//       go readFromFile()     // berjalan bersamaan
//
//  3. BACKGROUND TASK (Pekerjaan di Latar Belakang)
//     Kirim email, push notifikasi, tulis log, proses gambar —
//     semua bisa dilempar ke goroutine agar response ke user lebih cepat.
//
//       func beliProduk(userID int) {
//           simpanOrder(userID)             // harus selesai dulu
//           go kirimEmailKonfirmasi(userID) // tidak perlu tunggu
//           go updateStokGudang(userID)     // tidak perlu tunggu
//           return "Pembelian berhasil!"    // langsung balas user
//       }
//
//  4. PEMROSESAN DATA PARALEL (ETL, Batch Processing)
//     Proses ribuan data sekaligus — tiap item diproses goroutine sendiri
//     atau dibagi ke worker pool (lihat Modul 09).
//
//       for _, data := range semuaData {
//           go proses(data)   // semua data diproses bersamaan
//       }
//
//  5. TIMEOUT & DEADLINE
//     Jalankan operasi di goroutine, batalkan kalau terlalu lambat.
//     Tanpa goroutine, satu operasi lambat akan membekukan seluruh program.
//     (Lihat Modul 05 - select timeout, dan Modul 07 - context)
//
//  6. PIPELINE PEMROSESAN DATA STREAM
//     Data mengalir dari satu goroutine ke goroutine lain seperti
//     ban berjalan — cocok untuk streaming, ETL, log processing.
//     (Lihat Modul 08 - Pipeline Pattern)
//
//  ── GOROUTINE vs THREAD OS ──────────────────────────────────
//
//    Thread OS  : berat (~1-8 MB per thread), dikelola OS, lambat dibuat
//    Goroutine  : ringan (~2-8 KB, tumbuh sesuai kebutuhan), dikelola Go
//
//    Dalam 1 detik, Go bisa buat dan hancurkan jutaan goroutine.
//    Dalam 1 detik, OS hanya sanggup buat ribuan thread.
//
//  ── KAPAN SEBAIKNYA PAKAI GOROUTINE ────────────────────────
//
//  PAKAI goroutine ketika:
//
//  ✓ Pekerjaan bisa dilakukan BERSAMAAN dan tidak saling bergantung
//    Contoh: fetch data dari 3 API berbeda sekaligus, bukan satu per satu.
//
//  ✓ Ada operasi I/O yang LAMBAT (database, network, file)
//    CPU terlalu cepat untuk menunggu I/O — lebih baik kerjakan hal lain
//    selagi menunggu. Goroutine sangat cocok untuk ini.
//
//  ✓ Ada pekerjaan BACKGROUND yang tidak perlu ditunggu hasilnya
//    Kirim email, tulis log audit, push notifikasi — user tidak perlu
//    tunggu ini selesai untuk dapat response.
//
//  ✓ Ingin memproses banyak data secara PARALEL
//    Punya slice 10.000 item yang harus diproses? Bagi ke worker pool
//    (Modul 09) agar selesai jauh lebih cepat.
//
//  ✓ Menangani banyak KONEKSI BERSAMAAN (server)
//    Setiap koneksi masuk perlu diproses sendiri tanpa menghambat lainnya.
//
//  ── KAPAN SEBAIKNYA TIDAK PAKAI GOROUTINE ───────────────────
//
//  ✗ Pekerjaan HARUS berurutan (step 2 butuh hasil step 1)
//    Kalau ada ketergantungan antar langkah, goroutine tidak membantu.
//    Contoh: validasi input → simpan DB → kirim email konfirmasi.
//    Ketiganya harus urut, tidak bisa paralel.
//
//  ✗ Logika SEDERHANA dan cepat (tidak ada I/O, tidak ada penantian)
//    Goroutine punya overhead kecil (scheduling, komunikasi channel).
//    Untuk kalkulasi sepele yang selesai dalam microsecond,
//    goroutine justru lebih lambat dari sequential biasa.
//
//  ✗ Kamu belum siap mengelola SINKRONISASI-nya
//    Goroutine tanpa sinkronisasi yang benar → race condition, deadlock,
//    goroutine leak. Jangan pakai goroutine kalau belum paham
//    WaitGroup, Mutex, dan Channel (Modul 02-06).
//
//  ✗ Data HARUS dijamin tidak hilang kalau program crash
//    Goroutine hidup dalam memori program. Kalau program mati,
//    semua goroutine yang sedang berjalan ikut mati dan data hilang.
//    Untuk kasus ini, pakai message broker (Kafka, RabbitMQ).
//
//  ✗ Komunikasi perlu lintas SERVICE atau lintas SERVER
//    Goroutine hanya bekerja dalam satu program di satu proses.
//    Untuk komunikasi antar microservice, pakai Kafka/RabbitMQ/gRPC.
//
//  ── RINGKASAN SINGKAT ───────────────────────────────────────
//
//  Pertanyaan kunci sebelum pakai goroutine:
//  "Apakah pekerjaan ini BISA dan AMAN dilakukan bersamaan?"
//
//  Kalau ya  → goroutine bisa membantu
//  Kalau tidak → jangan dipaksa, sequential justru lebih mudah di-debug
//
//  MASALAH DI FILE INI:
//  Setelah "go cetakAngka("X")", fungsi main() tetap jalan terus.
//  Kalau main() selesai lebih dulu, semua goroutine langsung MATI
//  walau belum selesai. Untuk mencegah ini, kita pakai time.Sleep
//  sebagai solusi SEMENTARA. Ini cara yang BURUK karena kita
//  hanya menebak-nebak berapa lama goroutine butuh waktu.
//  Solusi yang benar ada di Modul 02 (WaitGroup).
//
//  JALANKAN:  go run ./01_goroutine_dasar/
// ============================================================

package main

import (
	"fmt"
	"time"
)

func cetakAngka(nama string) {
	for i := 1; i <= 5; i++ {
		fmt.Printf("[%s] angka: %d\n", nama, i)
		time.Sleep(100 * time.Millisecond)
	}
}

func main() {
	fmt.Println("=== BELAJAR GOROUTINE DASAR ===")
	fmt.Println()

	// Tanpa goroutine — berjalan berurutan (sequential)
	fmt.Println("-- Sequential (tanpa goroutine) --")
	cetakAngka("A")
	cetakAngka("B")

	fmt.Println()
	fmt.Println("-- Concurrent (dengan goroutine) --")

	// Dengan goroutine — berjalan bersamaan
	go cetakAngka("X")
	go cetakAngka("Y")

	// Kita harus tunggu goroutine selesai.
	// Cara paling sederhana (tapi BURUK): pakai Sleep.
	// Di file berikutnya kita pakai WaitGroup yang benar.
	time.Sleep(700 * time.Millisecond)

	fmt.Println()
	fmt.Println("Perhatikan: output X dan Y bercampur — itulah concurrent!")
}
