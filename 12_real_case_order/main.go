package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// ============================================================
//  REAL CASE: SISTEM ORDER MAKANAN ONLINE (v2 — dengan error handling)
// ============================================================
//
//  PELAJARAN DARI VERSI SEBELUMNYA:
//  Pembayaran dan notifikasi dijalankan BERSAMAAN — ini salah!
//  Kalau pembayaran gagal tapi notifikasi sudah terkirim,
//  pelanggan dapat notif "order berhasil" padahal bayarnya gagal.
//
//  URUTAN YANG BENAR:
//
//    STEP 1 — Sequential (ada ketergantungan, tidak bisa paralel):
//      cek stok → proses pembayaran
//      Kalau salah satu gagal → BERHENTI, rollback stok
//
//    STEP 2 — Concurrent (independen, boleh paralel):
//      Setelah pembayaran SUKSES, baru jalankan bersamaan:
//        → kirim email konfirmasi
//        → kirim push notifikasi
//        → update riwayat order
//      Kalau salah satu gagal → tidak kritis, catat di log saja
//
//  VISUALISASI:
//
//    cek stok ──► bayar ──► SUKSES
//                               │
//                               ├── go kirimEmail()    ──┐
//                               ├── go kirimPushNotif() ──┤ bersamaan
//                               └── go updateRiwayat()  ──┘
//
//  TEKNIK BARU DI VERSI INI:
//  → Rollback stok kalau pembayaran gagal
//  → Simulasi pembayaran bisa gagal (30% kemungkinan)
//  → Notifikasi paralel hanya dijalankan setelah bayar sukses
// ============================================================

// ── Tipe Data ────────────────────────────────────────────────

type Order struct {
	ID        int
	Menu      string
	Harga     int
	Pelanggan string
}

type HasilProses struct {
	OrderID int
	Sukses  bool
	Pesan   string
}

type HasilNotifikasi struct {
	Tipe  string
	Pesan string
	Err   error
}

// ── Stok Manager — pakai MUTEX ───────────────────────────────

type StokManager struct {
	mu   sync.RWMutex
	stok map[string]int
}

func NewStokManager() *StokManager {
	return &StokManager{
		stok: map[string]int{
			"Nasi Goreng": 5,
			"Mie Ayam":    4,
			"Soto":        3,
		},
	}
}

func (s *StokManager) KurangiStok(menu string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stok[menu] <= 0 {
		return false
	}
	s.stok[menu]--
	return true
}

func (s *StokManager) RollbackStok(menu string) {
	// kembalikan stok kalau pembayaran gagal
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stok[menu]++
}

func (s *StokManager) TampilStok() {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for menu, jumlah := range s.stok {
		fmt.Printf("    %-15s: %d porsi\n", menu, jumlah)
	}
}

// ── STEP 1: Pembayaran — Sequential, bisa gagal ──────────────

func prosesPembayaran(order Order) error {
	time.Sleep(time.Duration(rand.Intn(150)+100) * time.Millisecond)

	// simulasi 30% kemungkinan gagal (kartu ditolak, saldo kurang, dll)
	if rand.Intn(10) < 3 {
		return fmt.Errorf("pembayaran ditolak — saldo tidak cukup")
	}
	return nil
}

// ── STEP 2: Notifikasi — Concurrent, setelah bayar sukses ────
//
// Dijalankan HANYA setelah pembayaran berhasil.
// Ketiga notifikasi ini independen — boleh paralel.
// Kalau salah satu gagal, tidak membatalkan order.

func kirimEmail(order Order, ch chan<- HasilNotifikasi) {
	time.Sleep(time.Duration(rand.Intn(100)+50) * time.Millisecond)
	ch <- HasilNotifikasi{
		Tipe:  "Email",
		Pesan: fmt.Sprintf("email konfirmasi → %s@mail.com", order.Pelanggan),
	}
}

func kirimPushNotif(order Order, ch chan<- HasilNotifikasi) {
	time.Sleep(time.Duration(rand.Intn(80)+30) * time.Millisecond)
	ch <- HasilNotifikasi{
		Tipe:  "Push",
		Pesan: fmt.Sprintf("push notif → HP %s", order.Pelanggan),
	}
}

func updateRiwayat(order Order, ch chan<- HasilNotifikasi) {
	time.Sleep(time.Duration(rand.Intn(60)+20) * time.Millisecond)
	ch <- HasilNotifikasi{
		Tipe:  "Riwayat",
		Pesan: fmt.Sprintf("riwayat order #%d tersimpan", order.ID),
	}
}

func jalankanNotifikasi(order Order) {
	// 3 notifikasi jalan bersamaan setelah pembayaran sukses
	ch := make(chan HasilNotifikasi, 3)

	go kirimEmail(order, ch)
	go kirimPushNotif(order, ch)
	go updateRiwayat(order, ch)

	// kumpulkan hasil semua notifikasi
	for range 3 {
		hasil := <-ch
		if hasil.Err != nil {
			fmt.Printf("      [WARN] %s gagal: %v\n", hasil.Tipe, hasil.Err)
		} else {
			fmt.Printf("      [%s] %s\n", hasil.Tipe, hasil.Pesan)
		}
	}
}

// ── Proses Order: gabungan sequential + concurrent ───────────

func prosesOrder(order Order, stok *StokManager) HasilProses {
	prefix := fmt.Sprintf("Order #%d (%s - %s)", order.ID, order.Menu, order.Pelanggan)

	// STEP 1a: Cek & kurangi stok (sequential — harus duluan)
	if !stok.KurangiStok(order.Menu) {
		return HasilProses{
			OrderID: order.ID,
			Sukses:  false,
			Pesan:   fmt.Sprintf("%s → GAGAL: stok habis", prefix),
		}
	}

	// STEP 1b: Proses pembayaran (sequential — harus setelah stok)
	if err := prosesPembayaran(order); err != nil {
		// ROLLBACK stok karena bayar gagal!
		stok.RollbackStok(order.Menu)
		return HasilProses{
			OrderID: order.ID,
			Sukses:  false,
			Pesan:   fmt.Sprintf("%s → GAGAL: %v (stok dikembalikan)", prefix, err),
		}
	}

	// STEP 2: Notifikasi (concurrent — hanya setelah bayar sukses)
	fmt.Printf("  ✓ %s → pembayaran sukses, kirim notifikasi...\n", prefix)
	jalankanNotifikasi(order)

	return HasilProses{
		OrderID: order.ID,
		Sukses:  true,
		Pesan:   fmt.Sprintf("%s → SELESAI (Rp %s)", prefix, formatRupiah(order.Harga)),
	}
}

// ── Rekap Pendapatan — pakai CHANNEL ─────────────────────────

func rekapPendapatan(ch <-chan int, selesai chan<- int) {
	total := 0
	for harga := range ch {
		total += harga
	}
	selesai <- total
}

// ── Main ─────────────────────────────────────────────────────

func main() {
	fmt.Println("=== SISTEM ORDER MAKANAN (v2 — dengan error handling) ===")
	fmt.Println()

	stok := NewStokManager()

	fmt.Println("Stok awal:")
	stok.TampilStok()
	fmt.Println()

	orders := []Order{
		{1, "Nasi Goreng", 25000, "Budi"},
		{2, "Mie Ayam", 15000, "Ani"},
		{3, "Soto", 20000, "Citra"},
		{4, "Nasi Goreng", 25000, "Dodi"},
		{5, "Mie Ayam", 15000, "Eka"},
		{6, "Soto", 20000, "Fajar"},
		{7, "Nasi Goreng", 25000, "Gina"},
		{8, "Nasi Goreng", 25000, "Hani"},
		{9, "Soto", 20000, "Irwan"},
		{10, "Mie Ayam", 15000, "Joko"},
	}

	chPendapatan := make(chan int, len(orders))
	chTotal := make(chan int)
	go rekapPendapatan(chPendapatan, chTotal)

	fmt.Printf("Memproses %d order secara bersamaan...\n", len(orders))
	fmt.Println()

	var wg sync.WaitGroup
	start := time.Now()

	for _, order := range orders {
		wg.Add(1)
		go func(o Order) {
			defer wg.Done()
			hasil := prosesOrder(o, stok)
			if hasil.Sukses {
				chPendapatan <- o.Harga
			} else {
				fmt.Printf("  ✗ %s\n", hasil.Pesan)
			}
		}(order)
	}

	wg.Wait()
	close(chPendapatan)
	total := <-chTotal

	fmt.Println()
	fmt.Printf("Selesai dalam : %v\n", time.Since(start))
	fmt.Println()
	fmt.Println("Stok akhir:")
	stok.TampilStok()
	fmt.Println()
	fmt.Printf("Total pendapatan: Rp %s\n", formatRupiah(total))
}

func formatRupiah(angka int) string {
	s := fmt.Sprintf("%d", angka)
	hasil := ""
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			hasil += "."
		}
		hasil += string(c)
	}
	return hasil
}
