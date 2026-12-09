package main

import (
	"fmt"
	"runtime"
	"time"
)

// func sapa(nama string) {
// 	for i := range 3 {
// 		fmt.Printf("halo %s (%d)\n", nama, i)
// 		time.Sleep(10 * time.Millisecond)
// 	}
// }

// func main() {
// 	go sapa("Andi") // berjalan di goroutine baru
// 	go sapa("Budi") // berjalan di goroutine baru lainnya
// 	sapa("Citra")   // berjalan di main goroutine

// 	fmt.Println("selesai")
// }

// func ambilData(server string) {
// 	time.Sleep(100 * time.Millisecond) // pura-pura menunggu jaringan
// 	fmt.Println("dapat data dari", server)
// }

// func main() {
// 	servers := []string{"server-A", "server-B", "server-C"}

// 	// mulai := time.Now()
// 	// for _, s := range servers {
// 	// 	ambilData(s)
// 	// }
// 	// fmt.Println("berurutan :", time.Since(mulai).Round(10*time.Millisecond))

// 	mulai := time.Now()
// 	var wg sync.WaitGroup
// 	for _, s := range servers {
// 		wg.Add(1)
// 		go func() {
// 			defer wg.Done()
// 			ambilData(s)
// 		}()
// 	}
// 	wg.Wait()
// 	fmt.Println("konkuren  :", time.Since(mulai).Round(10*time.Millisecond))
// }

// func unduh(file string, wg *sync.WaitGroup) {
// 	defer wg.Done() // WAJIB: kurangi penghitung saat selesai, apa pun yang terjadi
// 	time.Sleep(50 * time.Millisecond)
// 	fmt.Println("selesai unduh", file)
// }

// func main() {
// 	files := []string{"a.zip", "b.zip", "c.zip", "d.zip"}

// 	var wg sync.WaitGroup
// 	for _, f := range files {
// 		wg.Add(1) // tambah SEBELUM go
// 		go unduh(f, &wg)
// 	}

// 	wg.Wait() // tunggu sampai semua Done
// 	fmt.Println("semua file selesai diunduh")
// }

// func main() {
// 	fmt.Println("CPU core      :", runtime.NumCPU())         // 8
// 	fmt.Println("GOMAXPROCS    :", runtime.GOMAXPROCS(0))    // 0 = hanya membaca, tidak mengubah 8
// 	fmt.Println("jumlah goroutine:", runtime.NumGoroutine()) // 1

// 	for range 3 {
// 		go func() { select {} }() // goroutine yang diam selamanya (hanya untuk demo)
// 	}
// 	fmt.Println("jumlah goroutine:", runtime.NumGoroutine())
// }

// func hitungBerat() {
// 	x := 0
// 	for i := range 200_000_000 {
// 		x += i % 7
// 	}
// 	_ = x
// }

// func jalankan(procs int) time.Duration {
// 	runtime.GOMAXPROCS(procs)
// 	mulai := time.Now()
// 	var wg sync.WaitGroup
// 	for range 4 {
// 		wg.Go(hitungBerat)
// 	}
// 	wg.Wait()
// 	return time.Since(mulai)
// }

// func main() {
// 	d1 := jalankan(1)
// 	d4 := jalankan(4)
// 	fmt.Println("GOMAXPROCS=1 lebih lambat dari GOMAXPROCS=4?", d1 > d4)
// 	fmt.Printf("percepatan sekitar %.1fx\n", float64(d1)/float64(d4))
// }

// func main() {
// 	counter := 0
// 	var wg sync.WaitGroup
// 	for range 1000 {
// 		wg.Go(func() {
// 			counter++ // DATA RACE
// 		})
// 	}
// 	wg.Wait()
// 	fmt.Println("counter:", counter)
// }

// func main() {
// 	var wg sync.WaitGroup

// 	// Cara 1: sync.Mutex (kunci)
// 	var mu sync.Mutex
// 	counterA := 0
// 	for range 1000 {
// 		wg.Go(func() {
// 			mu.Lock()
// 			counterA++ // hanya satu goroutine yang boleh di sini pada satu waktu
// 			mu.Unlock()
// 		})
// 	}

// 	// Cara 2: sync/atomic (operasi atomik untuk angka sederhana)
// 	var counterB atomic.Int64
// 	for range 1000 {
// 		wg.Go(func() {
// 			counterB.Add(1)
// 		})
// 	}

// 	wg.Wait()
// 	fmt.Println("mutex :", counterA)
// 	fmt.Println("atomic:", counterB.Load())
// }

// cariCepat mengembalikan hasil pertama, tapi goroutine lainnya BOCOR.
func cariCepat() string {
	hasil := make(chan string) // unbuffered
	for _, server := range []string{"A", "B", "C"} {
		go func() {
			time.Sleep(10 * time.Millisecond)
			hasil <- "hasil dari " + server // 2 goroutine akan macet di sini selamanya
		}()
	}
	return <-hasil // hanya membaca SATU hasil
}

// cariCepatAman memakai buffered channel sehingga semua goroutine bisa selesai.
func cariCepatAman() string {
	hasil := make(chan string, 3) // buffer cukup untuk semua pengirim
	for _, server := range []string{"A", "B", "C"} {
		go func() {
			time.Sleep(10 * time.Millisecond)
			hasil <- "hasil dari " + server // tidak pernah macet
		}()
	}
	return <-hasil
}

func main() {
	fmt.Println("awal         :", runtime.NumGoroutine())

	for range 100 {
		cariCepat()
	}
	time.Sleep(50 * time.Millisecond)
	fmt.Println("versi bocor  :", runtime.NumGoroutine())

	awal := runtime.NumGoroutine()
	for range 100 {
		cariCepatAman()
	}
	time.Sleep(50 * time.Millisecond)
	fmt.Printf("versi aman   : %d (sebelumnya %d)\n", runtime.NumGoroutine(), awal)
}
