package main

import (
	"fmt"
	"math/rand"
	"time"
)

// Функция 1: расчёт факториала
func factorial(n int) {
	result := 1
	for i := 2; i <= n; i++ {
		result *= i
		time.Sleep(100 * time.Millisecond) // имитация задержки
	}
	fmt.Printf("Факториал %d = %d\n", n, result)
}

// Функция 2: генерация случайных чисел
func randomNumbers(count int) {
	for i := 0; i < count; i++ {
		num := rand.Intn(100)
		fmt.Printf("Случайное число: %d\n", num)
		time.Sleep(150 * time.Millisecond) // имитация задержки
	}
}

// Функция 3: вычисление суммы числового ряда
func sumSeries(n int) {
	sum := 0
	for i := 1; i <= n; i++ {
		sum += i
		time.Sleep(80 * time.Millisecond) // имитация задержки
	}
	fmt.Printf("Сумма чисел от 1 до %d = %d\n", n, sum)
}

func main() {
	// Запускаем горутины
	go factorial(5)
	go randomNumbers(5)
	go sumSeries(10)

	// Даём время на выполнение
	time.Sleep(2 * time.Second)
	fmt.Println("Все горутины завершены!")
}