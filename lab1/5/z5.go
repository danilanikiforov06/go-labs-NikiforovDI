package main

import "fmt"

// Функция сложения
func sum(a float64, b float64) float64 {
	return a + b
}

// Функция вычитания
func sub(a float64, b float64) float64 {
	return a - b
}

func main() {
	x := 10.5
	y := 3.2

	fmt.Println("Сумма:", sum(x, y))
	fmt.Println("Разность:", sub(x, y))
}
