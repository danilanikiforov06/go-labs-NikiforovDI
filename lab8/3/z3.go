package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	_ "modernc.org/sqlite"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

var db *sql.DB

// Централизованная обработка ошибок
func sendError(w http.ResponseWriter, message string, code int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

// Валидация пользователя
func validateUser(u User) string {
	if strings.TrimSpace(u.Name) == "" {
		return "Имя не может быть пустым"
	}
	if len(u.Name) < 2 {
		return "Имя должно быть не короче 2 символов"
	}
	if u.Age < 1 || u.Age > 150 {
		return "Возраст должен быть от 1 до 150"
	}
	return ""
}

func main() {
	var err error
	db, err = sql.Open("sqlite", "users.db")
	if err != nil {
		fmt.Println("Ошибка БД:", err)
		return
	}

	db.Exec(`CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		age INTEGER NOT NULL
	)`)

	var count int
	db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if count == 0 {
		db.Exec("INSERT INTO users (name, age) VALUES ('Анна', 25)")
		db.Exec("INSERT INTO users (name, age) VALUES ('Иван', 30)")
	}

	http.HandleFunc("/users", usersHandler)
	http.HandleFunc("/users/", userHandler)

	fmt.Println("Сервер запущен на порту 8082")
	http.ListenAndServe(":8082", nil)
}

func usersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method == "GET" {
		rows, err := db.Query("SELECT id, name, age FROM users")
		if err != nil {
			sendError(w, "Ошибка базы данных", 500)
			return
		}
		defer rows.Close()

		var users []User
		for rows.Next() {
			var u User
			rows.Scan(&u.ID, &u.Name, &u.Age)
			users = append(users, u)
		}
		if users == nil {
			users = []User{}
		}
		json.NewEncoder(w).Encode(users)

	} else if r.Method == "POST" {
		var u User
		err := json.NewDecoder(r.Body).Decode(&u)
		if err != nil {
			sendError(w, "Неверный формат JSON", 400)
			return
		}

		// Валидация
		if msg := validateUser(u); msg != "" {
			sendError(w, msg, 400)
			return
		}

		result, err := db.Exec("INSERT INTO users (name, age) VALUES (?, ?)", u.Name, u.Age)
		if err != nil {
			sendError(w, "Ошибка при добавлении", 500)
			return
		}
		id, _ := result.LastInsertId()
		u.ID = int(id)
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(u)

	} else {
		sendError(w, "Метод не разрешён", 405)
	}
}

func userHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	id, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/users/"))
	if err != nil {
		sendError(w, "Неверный ID", 400)
		return
	}

	if r.Method == "GET" {
		var u User
		err := db.QueryRow("SELECT id, name, age FROM users WHERE id = ?", id).Scan(&u.ID, &u.Name, &u.Age)
		if err != nil {
			sendError(w, "Пользователь не найден", 404)
			return
		}
		json.NewEncoder(w).Encode(u)

	} else if r.Method == "PUT" {
		var u User
		err := json.NewDecoder(r.Body).Decode(&u)
		if err != nil {
			sendError(w, "Неверный формат JSON", 400)
			return
		}

		// Валидация
		if msg := validateUser(u); msg != "" {
			sendError(w, msg, 400)
			return
		}

		result, err := db.Exec("UPDATE users SET name = ?, age = ? WHERE id = ?", u.Name, u.Age, id)
		if err != nil {
			sendError(w, "Ошибка при обновлении", 500)
			return
		}
		rows, _ := result.RowsAffected()
		if rows == 0 {
			sendError(w, "Пользователь не найден", 404)
			return
		}

		u.ID = id
		json.NewEncoder(w).Encode(u)

	} else if r.Method == "DELETE" {
		result, err := db.Exec("DELETE FROM users WHERE id = ?", id)
		if err != nil {
			sendError(w, "Ошибка при удалении", 500)
			return
		}
		rows, _ := result.RowsAffected()
		if rows == 0 {
			sendError(w, "Пользователь не найден", 404)
			return
		}
		w.WriteHeader(204)

	} else {
		sendError(w, "Метод не разрешён", 405)
	}
}
