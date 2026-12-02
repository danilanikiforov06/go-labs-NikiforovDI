package main

import "fmt"

func average(a, b int) float64 {
	return float64(a+b) / 2
}

func main() {
	var x, y int

	fmt.Print("Введите первое число: ")
	fmt.Scan(&x)

	fmt.Print("Введите второе число: ")
	fmt.Scan(&y)

	fmt.Println("Среднее значение:", average(x, y))
}
