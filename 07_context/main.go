// ============================================================
//  MODUL 07 — CONTEXT
// ============================================================
//
//  APA ITU CONTEXT?
//  context.Context adalah cara standar Go untuk:
//    1. Cancellation   — batalkan goroutine dari luar secara bersih
//    2. Timeout/Deadline — otomatis cancel setelah waktu tertentu
//    3. Nilai          — teruskan data request-scoped (misal user ID)
//
//  MASALAH YANG DIPECAHKAN:
//  Bayangkan satu HTTP request memicu 5 goroutine (query DB, call API, dll).
//  Kalau request dibatalkan klien di tengah jalan, bagaimana cara
//  memberitahu semua 5 goroutine itu untuk berhenti? Jawabannya: Context.
//
//  HIRARKI CONTEXT:
//  Context bisa diwariskan — cancel di parent otomatis cancel semua child.
//
//    Background (root)
//       └── WithCancel (ctx1)
//                └── WithTimeout (ctx2)   ← cancel ctx1 = cancel ctx2 juga
//
//  3 FUNGSI UTAMA:
//
//  1. context.WithCancel(parent)
//     → Kembalikan ctx baru + fungsi cancel()
//     → Panggil cancel() untuk membatalkan ctx dan semua child-nya
//     → Goroutine cek pembatalan lewat: case <-ctx.Done()
//
//  2. context.WithTimeout(parent, durasi)
//     → Sama seperti WithCancel, tapi otomatis cancel setelah durasi
//     → ctx.Err() akan return context.DeadlineExceeded
//     → Selalu defer cancel() walau pakai timeout (hindari resource leak)
//
//  3. context.WithValue(parent, key, value)
//     → Simpan nilai di context, bisa diambil oleh fungsi di bawahnya
//     → JANGAN simpan config atau dependency — hanya untuk data per-request
//       (user ID, request ID, trace ID, dsb)
//
//  KENAPA KEY PAKAI TIPE STRUCT KOSONG?
//
//    type keyUserID struct{}   // BENAR
//    ctx.Value(keyUserID{})
//
//    ctx.Value("userID")       // SALAH — package lain bisa tumpang tindih!
//
//  Dengan tipe unik milik package kita sendiri, tidak ada package lain
//  yang bisa "menebak" atau menimpa key tersebut secara tidak sengaja.
//
//  ATURAN PENTING:
//  → Context selalu menjadi parameter PERTAMA fungsi
//  → Jangan simpan context di struct — teruskan lewat parameter
//  → Selalu "defer cancel()" setelah WithCancel / WithTimeout
//    untuk memastikan resource context dibebaskan (mencegah goroutine leak)
//
//  JALANKAN:  go run ./07_context/
// ============================================================

package main

import (
	"context"
	"fmt"
	"time"
)

// simulasi kerja yang bisa dibatalkan
func kerjaDenganContext(ctx context.Context, id int) {
	for {
		select {
		case <-ctx.Done():
			fmt.Printf("Worker %d: dibatalkan — %v\n", id, ctx.Err())
			return
		default:
			fmt.Printf("Worker %d: bekerja...\n", id)
			time.Sleep(300 * time.Millisecond)
		}
	}
}

// simulasi query database dengan timeout
func queryDB(ctx context.Context, query string) (string, error) {
	ch := make(chan string, 1)

	go func() {
		// simulasi query lambat (700ms)
		time.Sleep(700 * time.Millisecond)
		ch <- "hasil query: [data dari DB]"
	}()

	select {
	case hasil := <-ch:
		return hasil, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// context dengan nilai (request-scoped)
type keyUserID struct{} // tipe khusus untuk kunci context

func handler(ctx context.Context) {
	userID := ctx.Value(keyUserID{})
	fmt.Println("Handler: userID dari context:", userID)
}

func main() {
	fmt.Println("=== BELAJAR CONTEXT ===")
	fmt.Println()

	// --- 1. WithCancel ---
	fmt.Println("-- 1. context.WithCancel --")
	ctx, cancel := context.WithCancel(context.Background())

	go kerjaDenganContext(ctx, 1)
	go kerjaDenganContext(ctx, 2)

	time.Sleep(700 * time.Millisecond)
	fmt.Println("Main: membatalkan context...")
	cancel() // kirim sinyal cancel ke SEMUA goroutine yang memakai ctx ini
	time.Sleep(100 * time.Millisecond)

	// --- 2. WithTimeout ---
	fmt.Println()
	fmt.Println("-- 2. context.WithTimeout --")

	ctxTimeout, cancelTimeout := context.WithTimeout(context.Background(), 400*time.Millisecond)
	defer cancelTimeout() // selalu defer cancel untuk hindari resource leak

	hasil, err := queryDB(ctxTimeout, "SELECT * FROM users")
	if err != nil {
		fmt.Println("Query gagal:", err) // akan timeout karena 700ms > 400ms
	} else {
		fmt.Println("Query berhasil:", hasil)
	}

	// query dengan timeout yang cukup
	ctxOK, cancelOK := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancelOK()

	hasil2, err2 := queryDB(ctxOK, "SELECT id FROM users")
	if err2 != nil {
		fmt.Println("Query gagal:", err2)
	} else {
		fmt.Println("Query berhasil:", hasil2)
	}

	// --- 3. WithValue ---
	fmt.Println()
	fmt.Println("-- 3. context.WithValue --")
	ctxVal := context.WithValue(context.Background(), keyUserID{}, "user-42")
	handler(ctxVal)
}
