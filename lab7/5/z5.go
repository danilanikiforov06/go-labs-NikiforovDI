package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

// Middleware для логирования запросов
func loggerMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now() // Засекаем время

		// Логируем запрос
		log.Printf("Метод: %s | URL: %s", r.Method, r.URL.Path)

		// Вызываем следующий обработчик
		next(w, r)

		// Логируем время выполнения
		log.Printf("Время выполнения: %v", time.Since(start))
	}
}

// GET /hello - приветствие
func helloHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Привет, мир! Это GET запрос."))
}

// GET /about - информация о сервере
func aboutHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Это простой HTTP-сервер на Go!"))
}

// GET /time - текущее время
func timeHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Текущее время: " + time.Now().Format("15:04:05")))
}

// POST /data - принимает JSON
func dataHandler(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Ошибка чтения", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var data map[string]interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		http.Error(w, "Неверный JSON", http.StatusBadRequest)
		return
	}

	fmt.Println("Получены данные:")
	for key, value := range data {
		fmt.Printf("  %s: %v\n", key, value)
	}

	w.Write([]byte("Данные получены!\n"))
}

func main() {
	// Регистрируем маршруты с middleware
	http.HandleFunc("/hello", loggerMiddleware(helloHandler))
	http.HandleFunc("/about", loggerMiddleware(aboutHandler))
	http.HandleFunc("/time", loggerMiddleware(timeHandler))
	http.HandleFunc("/data", loggerMiddleware(dataHandler))

	fmt.Println("Сервер запущен на порту 8080")
	fmt.Println("Доступные маршруты:")
	fmt.Println("  GET /hello  - приветствие")
	fmt.Println("  GET /about  - информация")
	fmt.Println("  GET /time   - текущее время")
	fmt.Println("  POST /data  - приём JSON")
	fmt.Println("\nЛогирование включено")

	http.ListenAndServe(":8080", nil)
}
