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

func sendError(w http.ResponseWriter, message string, code int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func setupDB(dbPath string) error {
	var err error
	db, err = sql.Open("sqlite", dbPath)
	if err != nil {
		return err
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		age INTEGER NOT NULL
	)`)
	return err
}

func main() {
	err := setupDB("users.db")
	if err != nil {
		fmt.Println("Ошибка БД:", err)
		return
	}

	var count int
	db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if count == 0 {
		db.Exec("INSERT INTO users (name, age) VALUES ('Анна', 25)")
		db.Exec("INSERT INTO users (name, age) VALUES ('Иван', 30)")
		fmt.Println("Добавлены пользователи")
	}

	http.HandleFunc("/users", usersHandler)
	http.HandleFunc("/users/", userHandler)

	fmt.Println("Сервер запущен на порту 8080")
	http.ListenAndServe(":8080", nil)
}

func usersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	switch r.Method {
	case "GET":
		rows, err := db.Query("SELECT id, name, age FROM users")
		if err != nil {
			sendError(w, "Ошибка БД", 500)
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

	case "POST":
		var u User
		err := json.NewDecoder(r.Body).Decode(&u)
		if err != nil {
			sendError(w, "Неверный JSON", 400)
			return
		}

		if strings.TrimSpace(u.Name) == "" {
			sendError(w, "Имя не может быть пустым", 400)
			return
		}
		if u.Age < 1 || u.Age > 150 {
			sendError(w, "Возраст от 1 до 150", 400)
			return
		}

		result, err := db.Exec("INSERT INTO users (name, age) VALUES (?, ?)", u.Name, u.Age)
		if err != nil {
			sendError(w, "Ошибка БД", 500)
			return
		}
		id, _ := result.LastInsertId()
		u.ID = int(id)
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(u)

	default:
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

	switch r.Method {
	case "GET":
		var u User
		err := db.QueryRow("SELECT id, name, age FROM users WHERE id = ?", id).Scan(&u.ID, &u.Name, &u.Age)
		if err != nil {
			sendError(w, "Не найден", 404)
			return
		}
		json.NewEncoder(w).Encode(u)

	case "PUT":
		var u User
		err := json.NewDecoder(r.Body).Decode(&u)
		if err != nil {
			sendError(w, "Неверный JSON", 400)
			return
		}
		if strings.TrimSpace(u.Name) == "" {
			sendError(w, "Имя не может быть пустым", 400)
			return
		}

		result, err := db.Exec("UPDATE users SET name = ?, age = ? WHERE id = ?", u.Name, u.Age, id)
		if err != nil {
			sendError(w, "Ошибка БД", 500)
			return
		}
		rows, _ := result.RowsAffected()
		if rows == 0 {
			sendError(w, "Не найден", 404)
			return
		}
		u.ID = id
		json.NewEncoder(w).Encode(u)

	case "DELETE":
		result, err := db.Exec("DELETE FROM users WHERE id = ?", id)
		if err != nil {
			sendError(w, "Ошибка БД", 500)
			return
		}
		rows, _ := result.RowsAffected()
		if rows == 0 {
			sendError(w, "Не найден", 404)
			return
		}
		w.WriteHeader(204)

	default:
		sendError(w, "Метод не разрешён", 405)
	}
}
