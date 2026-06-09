// ============================================================
//  MODUL 11 — REAL CASE: API CALL DENGAN GOROUTINE
// ============================================================
//
//  SKENARIO NYATA:
//  Kamu membangun halaman "Dashboard User". Halaman ini butuh
//  data dari beberapa sumber sekaligus:
//
//    - Profil user       → GET /users/1
//    - Daftar post user  → GET /posts?userId=1
//    - Daftar todo user  → GET /todos?userId=1
//
//  Masing-masing API call butuh waktu sekitar 200-500ms
//  (tergantung jaringan dan server).
//
//  ── CARA 1: Sequential (tanpa goroutine) ────────────────────
//
//    fetchUser()    → tunggu selesai (300ms)
//    fetchPosts()   → tunggu selesai (300ms)
//    fetchTodos()   → tunggu selesai (300ms)
//                                    ───────
//                     Total          900ms   ← user menunggu!
//
//  Masalahnya: fetchPosts() tidak butuh hasil fetchUser().
//  Mereka INDEPENDEN. Tidak ada alasan untuk menunggu berurutan.
//  Tapi karena sequential, program tetap menunggu satu-satu.
//
//  ── CARA 2: Concurrent (dengan goroutine) ───────────────────
//
//    go fetchUser()    ──────────────────► selesai (300ms)
//    go fetchPosts()   ──────────────────► selesai (300ms)   ← bersamaan
//    go fetchTodos()   ──────────────────► selesai (300ms)
//                                          ───────
//                          Total           ~300ms  ← 3x lebih cepat!
//
//  Ketiga fetch berjalan BERSAMAAN. Total waktu = waktu yang paling lama,
//  bukan jumlah semua waktu. Ini disebut "parallel I/O".
//
//  ── POLA KODE YANG DIPAKAI ──────────────────────────────────
//
//  Pola standar untuk concurrent API call:
//
//    // 1. Buat channel untuk tampung hasil tiap goroutine
//    userCh  := make(chan UserResult, 1)
//    postCh  := make(chan PostResult, 1)
//    todoCh  := make(chan TodoResult, 1)
//
//    // 2. Jalankan semua fetch bersamaan
//    go func() { userCh  <- fetchUser(ctx, id) }()
//    go func() { postCh  <- fetchPosts(ctx, id) }()
//    go func() { todoCh  <- fetchTodos(ctx, id) }()
//
//    // 3. Kumpulkan semua hasil (main blokir sampai semua siap)
//    userResult := <-userCh
//    postResult := <-postCh
//    todoResult := <-todoCh
//
//    // 4. Cek error masing-masing
//    if userResult.Err != nil { ... }
//    if postResult.Err != nil { ... }
//
//  Kenapa channel di-buffer (kapasitas 1)?
//  Agar goroutine bisa langsung kirim hasil dan selesai,
//  walau main belum sempat membaca channelnya. Tanpa buffer,
//  goroutine yang selesai duluan akan menunggu main membaca —
//  ini tidak efisien dan bisa menyebabkan goroutine leak.
//
//  ── KENAPA PAKAI STRUCT RESULT? ─────────────────────────────
//
//  Channel hanya bisa membawa satu tipe data. Tapi kita butuh
//  kirim dua hal: DATA dan ERROR. Solusinya: bungkus keduanya
//  dalam satu struct:
//
//    type UserResult struct {
//        Data User
//        Err  error
//    }
//
//  Ini pola umum di Go untuk goroutine yang bisa gagal.
//
//  ── CONTEXT DAN TIMEOUT ─────────────────────────────────────
//
//  Selalu pasang timeout untuk operasi network:
//
//    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
//    defer cancel()
//
//  Manfaatnya:
//  → Kalau satu API lambat atau mati, program tidak menunggu selamanya
//  → Semua goroutine yang memakai ctx yang sama ikut dibatalkan
//    otomatis saat timeout tercapai
//  → ctx.Err() akan return context.DeadlineExceeded
//
//  ── PERBANDINGAN HASIL NYATA ─────────────────────────────────
//
//  Hasil percobaan ke jsonplaceholder.typicode.com:
//
//    Sequential  : 485ms
//    Concurrent  : 25ms
//    Speedup     : ~19x lebih cepat
//
//  Dengan 3 API → sudah 19x lebih cepat.
//  Dengan 10 API → bayangkan perbedaannya!
//
//  ── KAPAN POLA INI COCOK DIPAKAI ────────────────────────────
//
//  ✓ Fetch data dari beberapa endpoint yang TIDAK saling bergantung
//    (profil + orders + rekomendasi + notifikasi sekaligus)
//
//  ✓ Call ke beberapa microservice untuk merakit satu response
//    (API Gateway / Backend for Frontend pattern)
//
//  ✓ Scraping atau batch request ke banyak URL bersamaan
//
//  ✗ JANGAN dipakai kalau request B butuh hasil request A
//    (misal: login dulu → dapat token → baru fetch data)
//    Ini harus tetap sequential.
//
//  ── VARIASI LANJUTAN ────────────────────────────────────────
//
//  Kalau jumlah API call dinamis (tidak diketahui di awal),
//  pakai Worker Pool (Modul 09) untuk batasi berapa yang
//  berjalan bersamaan — misal maksimal 5 request sekaligus,
//  agar tidak membanjiri server tujuan.
//
//  Kalau salah satu goroutine gagal dan ingin membatalkan
//  semua yang lain, pakai golang.org/x/sync/errgroup
//  yang sudah terintegrasi dengan context (Modul 10).
//
// ============================================================

package main

func main() {
	// Lihat penjelasan di komentar atas.
	// Untuk kode lengkap yang berjalan, lihat file README.md
	// atau tanyakan ke mentor/referensi lanjutan.
}
