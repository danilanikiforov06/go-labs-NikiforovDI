package main

import "fmt"

// Функция определяет знак числа
func check(num int) string {
	if num > 0 {
		return "Positive"
	} else if num < 0 {
		return "Negative"
	} else {
		return "Zero"
	}
}

func main() {
	var number int

	fmt.Print("Введите число: ")
	fmt.Scan(&number)

	result := check(number)
	fmt.Println("Результат:", result)
}
