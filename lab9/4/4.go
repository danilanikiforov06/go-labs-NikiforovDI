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

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

var url = "http://localhost:8083"
var token = ""
var scanner = bufio.NewScanner(os.Stdin)

func main() {
	if !login() {
		fmt.Println("Вход не выполнен. Выход.")
		return
	}

	for {
		fmt.Println("\n=== УПРАВЛЕНИЕ ПОЛЬЗОВАТЕЛЯМИ ===")
		fmt.Println("1. Показать всех")
		fmt.Println("2. Найти по ID")
		fmt.Println("3. Добавить")
		fmt.Println("4. Обновить")
		fmt.Println("5. Удалить")
		fmt.Println("0. Выход")
		fmt.Print("Выберите действие: ")

		if !scanner.Scan() {
			break
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			getAll()
		case "2":
			getOne()
		case "3":
			add()
		case "4":
			update()
		case "5":
			deleteUser()
		case "0":

			if err := scanner.Err(); err != nil {
				fmt.Println("Ошибка чтения ввода:", err)
			}
			return
		default:
			fmt.Println("Нет такого пункта.")
		}
	}
}

// Функция логина
func login() bool {
	fmt.Print("Введите логин: ")
	scanner.Scan()
	user := scanner.Text()

	fmt.Print("Введите пароль: ")
	scanner.Scan()
	pass := scanner.Text()

	creds := map[string]string{"username": user, "password": pass}
	data, _ := json.Marshal(creds)

	resp, err := http.Post(url+"/login", "application/json", bytes.NewBuffer(data))
	if err != nil {
		fmt.Println("Сервер недоступен:", err)
		return false
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		fmt.Println("Неверные данные (код:", resp.StatusCode, ")")
		return false
	}

	var res map[string]string
	body, _ := io.ReadAll(resp.Body)
	json.Unmarshal(body, &res)
	token = res["token"]

	fmt.Println("Вход выполнен! Токен получен.")
	return true
}

// Вспомогательная функция для создания запроса с токеном
func makeRequest(method, path string, body []byte) *http.Response {
	req, _ := http.NewRequest(method, url+path, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	req.Header.Set("Authorization", token)

	client := &http.Client{}
	resp, _ := client.Do(req)
	return resp
}

func getAll() {
	resp := makeRequest("GET", "/users", nil)
	if resp == nil {
		fmt.Println("Ошибка запроса")
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		printErr(body)
		return
	}

	var users []User
	json.Unmarshal(body, &users)
	fmt.Println("\n--- Список пользователей ---")
	for _, u := range users {
		fmt.Printf("ID: %d | Имя: %s | Возраст: %d\n", u.ID, u.Name, u.Age)
	}
}

func getOne() {
	fmt.Print("Введите ID: ")
	scanner.Scan()
	id, _ := strconv.Atoi(scanner.Text())

	resp := makeRequest("GET", fmt.Sprintf("/users/%d", id), nil)
	if resp == nil {
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		printErr(body)
		return
	}
	var u User
	json.Unmarshal(body, &u)
	fmt.Printf("Найден: %s, %d лет\n", u.Name, u.Age)
}

func add() {
	var u User
	fmt.Print("Введите имя: ")
	scanner.Scan()
	u.Name = scanner.Text()
	fmt.Print("Введите возраст: ")
	scanner.Scan()
	u.Age, _ = strconv.Atoi(scanner.Text())

	jsonData, _ := json.Marshal(u)
	resp := makeRequest("POST", "/users", jsonData)
	if resp == nil {
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 201 {
		printErr(body)
		return
	}
	fmt.Println("Пользователь добавлен!")
}

func update() {
	fmt.Print("Введите ID: ")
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
	resp := makeRequest("PUT", fmt.Sprintf("/users/%d", id), jsonData)
	if resp == nil {
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		printErr(body)
		return
	}
	fmt.Println("Данные обновлены!")
}

func deleteUser() {
	fmt.Print("Введите ID: ")
	scanner.Scan()
	id, _ := strconv.Atoi(scanner.Text())

	resp := makeRequest("DELETE", fmt.Sprintf("/users/%d", id), nil)
	if resp == nil {
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != 204 {
		body, _ := io.ReadAll(resp.Body)
		printErr(body)
		return
	}
	fmt.Println("Пользователь удален!")
}

func printErr(body []byte) {
	var errData map[string]string
	if err := json.Unmarshal(body, &errData); err == nil {
		fmt.Println("Ошибка:", errData["error"])
	} else {
		fmt.Println("Ошибка сервера:", string(body))
	}
}
