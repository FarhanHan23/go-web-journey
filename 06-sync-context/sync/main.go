package main

import (
	"fmt"
	"sync"
)

// func main() {
// 	counter := 0
// 	var wg sync.WaitGroup

// 	for range 1000 {
// 		wg.Add(1)
// 		go func() {
// 			defer wg.Done()
// 			counter++ // DATA RACE: banyak goroutine menulis tanpa sinkronisasi
// 		}()
// 	}

// 	wg.Wait()
// 	fmt.Println("Counter:", counter)
// }

// Counter aman dipakai banyak goroutine sekaligus.
type Counter struct {
	mu    sync.Mutex // melindungi field di bawahnya
	nilai map[string]int
}

func NewCounter() *Counter {
	return &Counter{nilai: make(map[string]int)}
}

func (c *Counter) Inc(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.nilai[key]++
}

func (c *Counter) Get(key string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.nilai[key]
}

func main() {
	c := NewCounter()
	var wg sync.WaitGroup

	for range 1000 {
		wg.Go(func() { // Go 1.25+: Add(1) + go + Done() sekaligus
			c.Inc("klik")
		})
	}

	wg.Wait()
	fmt.Println("Total klik:", c.Get("klik"))
}
