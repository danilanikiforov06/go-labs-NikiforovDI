package main

import (
	"fmt"
)

// Функция переворачивает строку
func reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// Воркер: берёт задачу из канала, обрабатывает, отправляет результат
func worker(id int, tasks <-chan string, results chan<- string) {
	for task := range tasks {
		fmt.Printf("Воркер %d: обрабатываю '%s'\n", id, task)
		results <- reverse(task)
	}
}

func main() {
	var numWorkers int

	fmt.Print("Сколько воркеров запустить? ")
	fmt.Scan(&numWorkers)

	// Создаём каналы
	tasks := make(chan string, 10)
	results := make(chan string, 10)

	// Запускаем воркеров
	for i := 1; i <= numWorkers; i++ {
		go worker(i, tasks, results)
	}

	// Список задач
	taskList := []string{
		"Привет",
		"Golang",
		"Мир",
		"Воркер",
		"Канал",
		"Горутина",
	}

	// Отправляем задачи в канал
	for _, task := range taskList {
		tasks <- task
	}
	close(tasks) // задачи закончились

	// Получаем результаты
	for i := 0; i < len(taskList); i++ {
		fmt.Println("Результат:", <-results)
	}
}
