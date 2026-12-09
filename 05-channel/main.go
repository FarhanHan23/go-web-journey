package main

// unbuffered channel
// func main() {
// 	ch := make(chan string)

// 	go func() {
// 		fmt.Println("goroutine: sedang bekerja...")
// 		time.Sleep(100 * time.Millisecond)
// 		ch <- "hasil kerja" // memblokir sampai main menerima
// 		fmt.Println("goroutine: hasil sudah diterima main")
// 	}()

// 	fmt.Println("main: menunggu hasil...") // ini dijalankan pertama kali
// 	hasil := <-ch                          // memblokir sampai goroutine mengirim
// 	fmt.Println("main: dapat", hasil)

// 	time.Sleep(10 * time.Millisecond) // hanya agar baris terakhir goroutine sempat tercetak
// }

// buffered channel
// func main() {
// 	ch := make(chan string, 3)

// 	ch <- "a"                                     // tidak memblokir, buffer: [a]
// 	ch <- "b"                                     // tidak memblokir, buffer: [a b]
// 	fmt.Println("len:", len(ch), "cap:", cap(ch)) // len: 2 karena datanya baru 2. cap:3 karena di awal ditentukan kapasitasnya 3

// 	ch <- "c" // buffer penuh: [a b c]
// 	// ch <- "d" // akan memblokir (deadlock di sini karena tidak ada penerima)

// 	fmt.Println(<-ch) // FIFO: yang pertama masuk keluar duluan
// 	fmt.Println(<-ch)
// 	fmt.Println("len:", len(ch)) // len: 1
// 	fmt.Println(<-ch)
// }

// close & range
// func main() {
// 	ch := make(chan int, 2)
// 	ch <- 10
// 	ch <- 20
// 	close(ch)

// 	// FIFO, First In First Out
// 	v, ok := <-ch
// 	fmt.Println(v, ok) // sisa buffer masih bisa dibaca 10 true
// 	v, ok = <-ch
// 	fmt.Println(v, ok) // 20 true
// 	v, ok = <-ch
// 	fmt.Println(v, ok) // kosong & tertutup: zero value, ok=false
// 	v, ok = <-ch
// 	fmt.Println(v, ok) // tetap begitu, tidak pernah memblokir lagi
// }

// func hitung(n int, ch chan int) {
// 	for i := range n {
// 		ch <- i * i
// 	}
// 	close(ch) // WAJIB: kalau tidak, range di main menunggu selamanya
// }

// func main() {
// 	ch := make(chan int)
// 	go hitung(5, ch)

// 	for v := range ch {
// 		fmt.Println("terima", v)
// 	}
// 	fmt.Println("channel ditutup, loop selesai")
// }
