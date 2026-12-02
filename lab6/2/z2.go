package main

import "fmt"

// Горутина 1: генерирует числа Фибоначчи и отправляет в канал
func generate(ch chan int) {
	a, b := 0, 1
	for i := 0; i < 10; i++ {
		ch <- a
		a, b = b, a+b
	}
	close(ch)
}

// Горутина 2: читает числа из канала и выводит
func printNumbers(ch chan int) {
	for num := range ch {
		fmt.Println(num)
	}
}

func main() {
	ch := make(chan int)

	go generate(ch)
	printNumbers(ch)
}
