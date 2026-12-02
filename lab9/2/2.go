package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Структура пользователя
type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

var url = "http://localhost:8083/users"

func main() {
	for {
		fmt.Println("\n1. Показать всех")
		fmt.Println("2. Показать одного")
		fmt.Println("3. Добавить")
		fmt.Println("4. Обновить")
		fmt.Println("5. Удалить")
		fmt.Println("0. Выход")
		fmt.Print("Выбери пункт: ")

		var choice int
		fmt.Scan(&choice)

		if choice == 1 {
			getAll()
		} else if choice == 2 {
			getOne()
		} else if choice == 3 {
			add()
		} else if choice == 4 {
			update()
		} else if choice == 5 {
			deleteUser()
		} else if choice == 0 {
			break
		} else {
			fmt.Println("Нет такого пункта")
		}
	}
}

// Получить всех
func getAll() {
	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("Ошибка сети:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != 200 {
		var errData map[string]string
		json.Unmarshal(body, &errData)
		fmt.Println("Ошибка сервера:", errData["error"])
		return
	}

	var users []User
	json.Unmarshal(body, &users)

	fmt.Println("Список пользователей:")
	for _, u := range users {
		fmt.Printf("ID: %d, Имя: %s, Возраст: %d\n", u.ID, u.Name, u.Age)
	}
}

// Получить одного
func getOne() {
	var id int
	fmt.Print("Введите ID: ")
	fmt.Scan(&id)

	reqUrl := fmt.Sprintf("%s/%d", url, id)
	resp, err := http.Get(reqUrl)
	if err != nil {
		fmt.Println("Ошибка сети:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != 200 {
		var errData map[string]string
		json.Unmarshal(body, &errData)
		fmt.Println("Ошибка сервера:", errData["error"])
		return
	}

	var u User
	json.Unmarshal(body, &u)
	fmt.Printf("Найден: ID: %d, Имя: %s, Возраст: %d\n", u.ID, u.Name, u.Age)
}

func add() {
	var u User
	fmt.Print("Введите имя: ")
	fmt.Scan(&u.Name)
	fmt.Print("Введите возраст: ")
	fmt.Scan(&u.Age)

	jsonData, _ := json.Marshal(u)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Println("Ошибка сети:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != 201 {
		var errData map[string]string
		json.Unmarshal(body, &errData)
		fmt.Println("Ошибка сервера:", errData["error"])
		return
	}

	fmt.Println("Пользователь успешно добавлен")
}

func update() {
	var id int
	var u User
	fmt.Print("Введите ID: ")
	fmt.Scan(&id)
	fmt.Print("Введите новое имя: ")
	fmt.Scan(&u.Name)
	fmt.Print("Введите новый возраст: ")
	fmt.Scan(&u.Age)

	jsonData, _ := json.Marshal(u)
	reqUrl := fmt.Sprintf("%s/%d", url, id)

	// Создаем PUT запрос
	req, _ := http.NewRequest("PUT", reqUrl, bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Ошибка сети:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != 200 {
		var errData map[string]string
		json.Unmarshal(body, &errData)
		fmt.Println("Ошибка сервера:", errData["error"])
		return
	}

	fmt.Println("Пользователь успешно обновлен")
}

func deleteUser() {
	var id int
	fmt.Print("Введите ID: ")
	fmt.Scan(&id)

	reqUrl := fmt.Sprintf("%s/%d", url, id)

	req, _ := http.NewRequest("DELETE", reqUrl, nil)
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Ошибка сети:", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != 204 {
		body, _ := io.ReadAll(resp.Body)
		var errData map[string]string
		json.Unmarshal(body, &errData)
		fmt.Println("Ошибка сервера:", errData["error"])
		return
	}

	fmt.Println("Пользователь успешно удален")
}
