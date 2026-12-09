package main

import "fmt"

func kirim(nama string, n int) <-chan string {
	ch := make(chan string)
	go func() {
		defer close(ch)
		for i := 1; i <= n; i++ {
			ch <- fmt.Sprintf("%s-%d", nama, i)
		}
	}()
	return ch
}

func main() {
	a := kirim("A", 2)
	b := kirim("B", 3)

	total := 0
	for a != nil || b != nil {
		select {
		case v, ok := <-a:
			if !ok {
				fmt.Println("A selesai")
				a = nil // nonaktifkan case ini
				continue
			}
			fmt.Println(v)
			total++
		case v, ok := <-b:
			if !ok {
				fmt.Println("B selesai")
				b = nil
				continue
			}
			fmt.Println(v)
			total++
		}
	}
	fmt.Println("total:", total)
}
