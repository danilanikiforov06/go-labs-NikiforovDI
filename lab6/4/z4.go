package main

import (
	"fmt"
	"sync"
	"time"
)

var counter int
var mu sync.Mutex
var useMutex = true

func increment() {
	for i := 0; i < 1000; i++ {
		if useMutex {
			mu.Lock()
		}
		counter++
		if useMutex {
			mu.Unlock()
		}
	}
}

func main() {
	var wg sync.WaitGroup

	start := time.Now()

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			increment()
		}()
	}

	wg.Wait()
	fmt.Println("Счётчик:", counter)
	fmt.Println("Время:", time.Since(start))
}
