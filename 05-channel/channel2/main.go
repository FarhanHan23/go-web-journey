package main

import "fmt"

// produsen hanya boleh MENGIRIM ke out
// func produsen(out chan<- string) {
// 	for _, buah := range []string{"apel", "jeruk", "mangga"} {
// 		out <- buah
// 	}
// 	close(out)
// 	// v := <-out // ❌ compile error: cannot receive from send-only channel chan<- string out
// }

// // konsumen hanya boleh MENERIMA dari in
// func konsumen(in <-chan string, selesai chan<- int) {
// 	n := 0
// 	for buah := range in {
// 		fmt.Println("makan", buah)
// 		n++
// 	}
// 	selesai <- n
// 	// in <- "x"  // ❌ compile error: cannot send to receive-only channel <-chan string in
// 	// close(in)  // ❌ compile error: cannot close receive-only channel in
// }

// func main() {
// 	ch := make(chan string)
// 	selesai := make(chan int)

// 	go produsen(ch) // chan string otomatis jadi chan<- string
// 	go konsumen(ch, selesai)

// 	fmt.Println("total dimakan:", <-selesai)
// }

// func main() {
// 	email := make(chan string)
// 	sms := make(chan string)

// 	go func() {
// 		time.Sleep(30 * time.Millisecond)
// 		email <- "Tagihan bulan ini"
// 	}()
// 	go func() {
// 		time.Sleep(50 * time.Millisecond)
// 		sms <- "Kode OTP: 123456"
// 	}()

// 	for range 1 {
// 		select {
// 		case m := <-email:
// 			fmt.Println("📧 email:", m) // ini duluan yang muncul karena cuman 30 milisecond
// 		case m := <-sms:
// 			fmt.Println("📱 sms  :", m) // ini ga muncul karena 50 milisecond dan range nya cuman 1
// 		}
// 	}
// }

// func main() {
// 	data := make(chan int)
// 	berhenti := make(chan struct{})

// 	go func() {
// 		for i := 1; i <= 3; i++ {
// 			data <- i
// 			time.Sleep(10 * time.Millisecond)
// 		}
// 		close(berhenti)
// 	}()

// 	for {
// 		select {
// 		case v := <-data:
// 			fmt.Println("proses data", v)
// 		case <-berhenti:
// 			fmt.Println("sinyal berhenti diterima")
// 			return
// 		}
// 	}
// }

// func panggilAPI(lama time.Duration) <-chan string {
// 	ch := make(chan string, 1) // buffer 1 agar goroutine tidak bocor saat timeout
// 	go func() {
// 		time.Sleep(lama)
// 		ch <- fmt.Sprintf("respons (butuh %v)", lama)
// 	}()
// 	return ch
// }

// func main() {
// 	for _, lama := range []time.Duration{50 * time.Millisecond, 300 * time.Millisecond} {
// 		select {
// 		case r := <-panggilAPI(lama):
// 			fmt.Println("berhasil:", r)
// 		case <-time.After(100 * time.Millisecond):
// 			fmt.Println("timeout! API terlalu lama (>100ms)")
// 		}
// 	}
// }

// func main() {
// 	data := make(chan int)
// 	go func() {
// 		for i := 0; ; i++ {
// 			data <- i
// 			time.Sleep(30 * time.Millisecond)
// 		}
// 	}()

// 	batas := time.After(150 * time.Millisecond) // dibuat SEKALI di luar loop
// 	for {
// 		select {
// 		case v := <-data:
// 			fmt.Println("dapat", v)
// 		case <-batas:
// 			fmt.Println("waktu habis untuk seluruh proses")
// 			return
// 		}
// 	}
// }

// func main() {
// 	ticker := time.NewTicker(20 * time.Millisecond)
// 	defer ticker.Stop()
// 	selesai := time.After(40 * time.Millisecond)

// 	for {
// 		select {
// 		case <-ticker.C:
// 			fmt.Println("tick")
// 		case <-selesai:
// 			fmt.Println("stop")
// 			return
// 		}
// 	}
// }

func main() {
	ch := make(chan string, 1)

	// Terima non-blocking
	select {
	case m := <-ch:
		fmt.Println("dapat:", m)
	default:
		fmt.Println("belum ada pesan, lanjut kerja lain")
	}

	// Kirim non-blocking
	for _, m := range []string{"pesan-1", "pesan-2"} {
		select {
		case ch <- m:
			fmt.Println("terkirim:", m)
		default:
			fmt.Println("buffer penuh, dibuang:", m)
		}
	}

	fmt.Println("isi:", <-ch)
}
