package main

import "fmt"

func main() {
	a := 15
	b := 4

	sum := a + b
	razn := a - b
	product := a * b
	delenie := a / b
	ostatok := a % b

	// Вывод результатов
	fmt.Println("Первое число (a):", a)
	fmt.Println("Второе число (b):", b)
	fmt.Println("")
	fmt.Println("a + b =", sum)
	fmt.Println("a - b =", razn)
	fmt.Println("a * b =", product)
	fmt.Println("a / b =", delenie)
	fmt.Println("a % b =", ostatok)
}
