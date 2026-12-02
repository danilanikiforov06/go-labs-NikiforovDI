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

func main() {
	var err error

	// Открываем БД
	db, err = sql.Open("sqlite", "users.db")
	if err != nil {
		fmt.Println("ОШИБКА открытия БД:", err)
		return
	}
	fmt.Println("БД открыта")

	// Проверяем соединение
	err = db.Ping()
	if err != nil {
		fmt.Println("ОШИБКА соединения:", err)
		return
	}
	fmt.Println("Соединение с БД установлено")

	// Создаём таблицу
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		age INTEGER NOT NULL
	)`)
	if err != nil {
		fmt.Println("ОШИБКА создания таблицы:", err)
		return
	}
	fmt.Println("Таблица создана")

	// Добавляем начальных пользователей
	var count int
	db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if count == 0 {
		db.Exec("INSERT INTO users (name, age) VALUES ('Анна', 25)")
		db.Exec("INSERT INTO users (name, age) VALUES ('Иван', 30)")
		db.Exec("INSERT INTO users (name, age) VALUES ('Мария', 28)")
		fmt.Println("Добавлены начальные пользователи")
	}

	http.HandleFunc("/users", usersHandler)
	http.HandleFunc("/users/", userHandler)

	fmt.Println("Сервер запущен на порту 8081")
	http.ListenAndServe(":8081", nil)
}

func usersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method == "GET" {
		rows, err := db.Query("SELECT id, name, age FROM users")
		if err != nil {
			http.Error(w, "Ошибка БД", 500)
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
		json.NewDecoder(r.Body).Decode(&u)

		result, err := db.Exec("INSERT INTO users (name, age) VALUES (?, ?)", u.Name, u.Age)
		if err != nil {
			http.Error(w, "Ошибка БД", 500)
			return
		}
		id, _ := result.LastInsertId()
		u.ID = int(id)

		json.NewEncoder(w).Encode(u)
	}
}

func userHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	id, _ := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/users/"))

	if r.Method == "GET" {
		var u User
		err := db.QueryRow("SELECT id, name, age FROM users WHERE id = ?", id).Scan(&u.ID, &u.Name, &u.Age)
		if err != nil {
			http.Error(w, "Не найден", 404)
			return
		}
		json.NewEncoder(w).Encode(u)

	} else if r.Method == "PUT" {
		var u User
		json.NewDecoder(r.Body).Decode(&u)

		db.Exec("UPDATE users SET name = ?, age = ? WHERE id = ?", u.Name, u.Age, id)
		u.ID = id
		json.NewEncoder(w).Encode(u)

	} else if r.Method == "DELETE" {
		db.Exec("DELETE FROM users WHERE id = ?", id)
		w.WriteHeader(204)
	}
}
