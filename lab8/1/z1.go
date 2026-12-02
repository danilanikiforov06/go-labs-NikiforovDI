package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

var users = []User{
	{1, "Анна", 25},
	{2, "Иван", 30},
	{3, "Мария", 28},
}

var nextID = 4

func main() {
	// Все пользователи (GET, POST)
	http.HandleFunc("/users", usersHandler)

	// Один пользователь (GET, PUT, DELETE)
	http.HandleFunc("/users/", userHandler)

	fmt.Println("Сервер запущен на порту 8080")
	http.ListenAndServe(":8080", nil)
}

// Обработка /users
func usersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case "GET":
		// Список всех
		json.NewEncoder(w).Encode(users)

	case "POST":
		// Добавить нового
		var u User
		json.NewDecoder(r.Body).Decode(&u)
		u.ID = nextID
		nextID++
		users = append(users, u)
		json.NewEncoder(w).Encode(u)

	default:
		http.Error(w, "Метод не разрешён", 405)
	}
}

// Обработка /users/{id}
func userHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Получаем ID из URL
	id, _ := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/users/"))

	switch r.Method {
	case "GET":
		// Найти пользователя
		for _, u := range users {
			if u.ID == id {
				json.NewEncoder(w).Encode(u)
				return
			}
		}
		http.Error(w, "Не найден", 404)

	case "PUT":
		// Обновить
		var updated User
		json.NewDecoder(r.Body).Decode(&updated)
		for i, u := range users {
			if u.ID == id {
				users[i].Name = updated.Name
				users[i].Age = updated.Age
				json.NewEncoder(w).Encode(users[i])
				return
			}
		}
		http.Error(w, "Не найден", 404)

	case "DELETE":
		// Удалить
		for i, u := range users {
			if u.ID == id {
				users = append(users[:i], users[i+1:]...)
				w.WriteHeader(204)
				return
			}
		}
		http.Error(w, "Не найден", 404)

	default:
		http.Error(w, "Метод не разрешён", 405)
	}
}
