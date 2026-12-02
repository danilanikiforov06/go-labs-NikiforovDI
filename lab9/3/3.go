package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
)

// Структура пользователя
type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

var url = "http://localhost:8083/users" // Адрес твоего сервера

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n=== УПРАВЛЕНИЕ ПОЛЬЗОВАТЕЛЯМИ ===")
		fmt.Println("1. Показать всех пользователей")
		fmt.Println("2. Найти пользователя по ID")
		fmt.Println("3. Добавить пользователя")
		fmt.Println("4. Обновить данные пользователя")
		fmt.Println("5. Удалить пользователя")
		fmt.Println("0. Выход")
		fmt.Print("Выберите действие: ")

		scanner.Scan()
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			getAll()
		case "2":
			getOne(scanner)
		case "3":
			add(scanner)
		case "4":
			update(scanner)
		case "5":
			deleteUser(scanner)
		case "0":
			fmt.Println("До свидания!")
			return
		default:
			fmt.Println("Ошибка: нет такого пункта меню.")
		}
	}
}

// 1. Показать всех
func getAll() {
	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("Ошибка сети:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		printErr(body)
		return
	}

	var users []User
	json.Unmarshal(body, &users)

	fmt.Println("\n--- Список пользователей ---")
	for _, u := range users {
		fmt.Printf("ID: %d | Имя: %-10s | Возраст: %d\n", u.ID, u.Name, u.Age)
	}
}

// 2. Найти одного
func getOne(scanner *bufio.Scanner) {
	fmt.Print("Введите ID: ")
	scanner.Scan()
	id, _ := strconv.Atoi(scanner.Text())

	resp, err := http.Get(fmt.Sprintf("%s/%d", url, id))
	if err != nil {
		fmt.Println("Ошибка сети:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		printErr(body)
		return
	}

	var u User
	json.Unmarshal(body, &u)
	fmt.Printf("Найден: ID: %d, Имя: %s, Возраст: %d\n", u.ID, u.Name, u.Age)
}

// 3. Добавить
func add(scanner *bufio.Scanner) {
	var u User
	fmt.Print("Введите имя: ")
	scanner.Scan()
	u.Name = scanner.Text()

	fmt.Print("Введите возраст: ")
	scanner.Scan()
	u.Age, _ = strconv.Atoi(scanner.Text())

	jsonData, _ := json.Marshal(u)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Println("Ошибка сети:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusCreated {
		printErr(body)
		return
	}

	fmt.Println("Успешно: Пользователь добавлен!")
}

// 4. Обновить
func update(scanner *bufio.Scanner) {
	fmt.Print("Введите ID для обновления: ")
	scanner.Scan()
	id, _ := strconv.Atoi(scanner.Text())

	var u User
	fmt.Print("Введите новое имя: ")
	scanner.Scan()
	u.Name = scanner.Text()

	fmt.Print("Введите новый возраст: ")
	scanner.Scan()
	u.Age, _ = strconv.Atoi(scanner.Text())

	jsonData, _ := json.Marshal(u)
	req, _ := http.NewRequest(http.MethodPut, fmt.Sprintf("%s/%d", url, id), bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Ошибка сети:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		printErr(body)
		return
	}

	fmt.Println("Успешно: Данные обновлены!")
}

// 5. Удалить
func deleteUser(scanner *bufio.Scanner) {
	fmt.Print("Введите ID для удаления: ")
	scanner.Scan()
	id, _ := strconv.Atoi(scanner.Text())

	req, _ := http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/%d", url, id), nil)
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Ошибка сети:", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		printErr(body)
		return
	}

	fmt.Println("Успешно: Пользователь удален!")
}

func printErr(body []byte) {
	var errData map[string]string
	if err := json.Unmarshal(body, &errData); err == nil {
		fmt.Println("Ошибка сервера:", errData["error"])
	} else {
		fmt.Println("Ошибка сервера:", string(body))
	}
}
