package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

var users = []User{{1, "Анна", 25}, {2, "Иван", 30}}
var nextID = 3
var secret = []byte("super-secret-key")

func makeToken(user, role string) (string, error) {
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user": user,
		"role": role,
		"exp":  time.Now().Add(15 * time.Minute).Unix(),
	}).SignedString(secret)
}

func ok(w http.ResponseWriter, r *http.Request) bool {
	tokenStr := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) { return secret, nil })

	if err != nil || !token.Valid {
		http.Error(w, "Невалидный токен", 401)
		return false
	}

	if r.Method != "GET" && token.Claims.(jwt.MapClaims)["role"] != "admin" {
		http.Error(w, "Доступ запрещён: нужна роль admin", 403)
		return false
	}
	return true
}

func main() {
	http.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		var creds struct {
			User string `json:"user"`
			Pass string `json:"pass"`
		}
		json.NewDecoder(r.Body).Decode(&creds)

		role, ok := map[string]string{"admin": "admin", "user": "user"}[creds.User]
		if !ok || creds.Pass != "123" {
			http.Error(w, "Неверный логин или пароль", 401)
			return
		}

		token, _ := makeToken(creds.User, role)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"token": token})
	})

	http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if !ok(w, r) {
			return
		}
		if r.Method == "GET" {
			json.NewEncoder(w).Encode(users)
			return
		}
		if r.Method == "POST" {
			var u User
			json.NewDecoder(r.Body).Decode(&u)
			u.ID = nextID
			nextID++
			users = append(users, u)
			json.NewEncoder(w).Encode(u)
			return
		}
		http.Error(w, "Метод не разрешён", 405)
	})

	http.HandleFunc("/users/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if !ok(w, r) {
			return
		}

		id, _ := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/users/"))

		switch r.Method {
		case "GET":
			for _, u := range users {
				if u.ID == id {
					json.NewEncoder(w).Encode(u)
					return
				}
			}
			http.Error(w, "Не найден", 404)
		case "PUT":
			var upd User
			json.NewDecoder(r.Body).Decode(&upd)
			for i := range users {
				if users[i].ID == id {
					users[i].Name, users[i].Age = upd.Name, upd.Age
					json.NewEncoder(w).Encode(users[i])
					return
				}
			}
			http.Error(w, "Не найден", 404)
		case "DELETE":
			for i := range users {
				if users[i].ID == id {
					users = append(users[:i], users[i+1:]...)
					w.WriteHeader(204)
					return
				}
			}
			http.Error(w, "Не найден", 404)
		default:
			http.Error(w, "Метод не разрешён", 405)
		}
	})

	fmt.Println("Сервер запущен на порту 8080")
	http.ListenAndServe(":8080", nil)
}
