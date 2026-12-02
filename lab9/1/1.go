package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

// Структура для отправки и получения данных
type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func main() {
	serverURL := "http://localhost:8083/users"

	for {
		fmt.Println("\n=== МЕНЮ ===")
		fmt.Println("1. Показать всех (GET)")
		fmt.Println("2. Показать одного по ID (GET)")
		fmt.Println("3. Добавить нового (POST)")
		fmt.Println("4. Обновить по ID (PUT)")
		fmt.Println("5. Удалить по ID (DELETE)")
		fmt.Println("0. Выход")
		fmt.Print("Выбери действие: ")

		var choice int
		fmt.Scan(&choice)

		switch choice {
		case 1:
			// GET /users
			resp, err := http.Get(serverURL)
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			fmt.Println("Ответ сервера:", string(body))

		case 2:
			// GET /users/{id}
			var id int
			fmt.Print("Введи ID: ")
			fmt.Scan(&id)
			url := fmt.Sprintf("%s/%d", serverURL, id)
			resp, err := http.Get(url)
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			fmt.Println("Ответ сервера:", string(body))

		case 3:
			// POST /users
			var u User
			fmt.Print("Введи имя: ")
			fmt.Scan(&u.Name)
			fmt.Print("Введи возраст: ")
			fmt.Scan(&u.Age)

			jsonData, _ := json.Marshal(u) // Превращаем в JSON
			resp, err := http.Post(serverURL, "application/json", bytes.NewBuffer(jsonData))
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			fmt.Println("Ответ сервера:", string(body))

		case 4:
			// PUT /users/{id}
			var id int
			var u User
			fmt.Print("Введи ID для обновления: ")
			fmt.Scan(&id)
			fmt.Print("Введи новое имя: ")
			fmt.Scan(&u.Name)
			fmt.Print("Введи новый возраст: ")
			fmt.Scan(&u.Age)

			jsonData, _ := json.Marshal(u)
			url := fmt.Sprintf("%s/%d", serverURL, id)

			req, _ := http.NewRequest(http.MethodPut, url, bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")

			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			fmt.Println("Ответ сервера:", string(body))

		case 5:
			// DELETE /users/{id}
			var id int
			fmt.Print("Введи ID для удаления: ")
			fmt.Scan(&id)
			url := fmt.Sprintf("%s/%d", serverURL, id)

			// Создаём DELETE запрос
			req, _ := http.NewRequest(http.MethodDelete, url, nil)
			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}
			resp.Body.Close()
			fmt.Println("Пользователь удален (код ответа:", resp.StatusCode, ")")

		case 0:
			fmt.Println("Выход...")
			os.Exit(0)

		default:
			fmt.Println("Неверный выбор. Попробуй еще раз.")
		}
	}
}
