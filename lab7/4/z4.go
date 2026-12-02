package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func main() {
	// Регистрируем обработчики
	http.HandleFunc("/hello", helloHandler) // GET /hello
	http.HandleFunc("/data", dataHandler)   // POST /data

	fmt.Println("Сервер запущен на порту 8080")
	fmt.Println("GET  /hello  - приветствие")
	fmt.Println("POST /data   - приём JSON")

	// Запускаем сервер
	http.ListenAndServe(":8080", nil)
}

// GET /hello - возвращает приветствие
func helloHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Только GET", http.StatusMethodNotAllowed)
		return
	}
	w.Write([]byte("Привет, мир! Это GET запрос."))
}

// POST /data - принимает JSON и выводит в консоль
func dataHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Только POST", http.StatusMethodNotAllowed)
		return
	}

	// Читаем тело запроса
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Ошибка чтения", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Проверяем, что это JSON
	var data map[string]interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		http.Error(w, "Неверный JSON", http.StatusBadRequest)
		return
	}

	// Выводим в консоль
	fmt.Println("Получены данные:")
	for key, value := range data {
		fmt.Printf("  %s: %v\n", key, value)
	}

	// Отправляем ответ
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Данные получены!\n"))
}
