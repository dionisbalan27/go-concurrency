# Belajar Go Concurrency

Materi belajar dari dasar sampai lanjutan. Jalankan tiap file secara berurutan.

## Cara Menjalankan

```bash
cd 01_goroutine_dasar && go run main.go && cd ..
```

Atau jalankan semua sekaligus:
```bash
for dir in 0*/; do echo "=== $dir ==="; go run ./$dir; echo; done
```

## Daftar Materi

| No | Folder | Konsep |
|----|--------|--------|
| 01 | `01_goroutine_dasar` | Goroutine pertama, perbedaan sequential vs concurrent |
| 02 | `02_waitgroup` | `sync.WaitGroup` — cara benar menunggu goroutine |
| 03 | `03_channel_dasar` | Unbuffered channel, arah channel |
| 04 | `04_buffered_channel` | Buffered channel, `range`, `close` |
| 05 | `05_select` | `select` statement, timeout, non-blocking |
| 06 | `06_mutex_race_condition` | Race condition, `sync.Mutex`, `sync.RWMutex` |
| 07 | `07_context` | `context.WithCancel`, `WithTimeout`, `WithValue` |
| 08 | `08_pipeline_pattern` | Pipeline, Fan-Out, Fan-In |
| 09 | `09_worker_pool` | Worker Pool pattern |
| 10 | `10_errgroup_semaphore` | ErrGroup, Semaphore |

## Deteksi Race Condition

Go punya race detector bawaan:
```bash
go run -race ./06_mutex_race_condition/
```

## Urutan Belajar yang Disarankan

```
Goroutine → WaitGroup → Channel → Buffered Channel → Select
    → Mutex → Context → Pipeline → Worker Pool → ErrGroup
```
