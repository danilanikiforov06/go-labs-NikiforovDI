package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type Session struct {
	Role      string
	CSRFToken string
}

var (
	mu       sync.Mutex
	sessions = map[string]Session{}
	users    = []User{{1, "Анна", 25}, {2, "Иван", 30}, {3, "Мария", 28}}
	nextID   = 4
)

func token() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func deny(w http.ResponseWriter, msg string, code int) {
	http.Error(w, msg, code)
}

func check(w http.ResponseWriter, r *http.Request) string {
	c, err := r.Cookie("session_id")
	if err != nil {
		deny(w, "Нет сессии. Войдите заново.", 401)
		return ""
	}
	mu.Lock()
	s, ok := sessions[c.Value]
	mu.Unlock()
	if !ok {
		deny(w, "Сессия истекла или недействительна.", 401)
		return ""
	}
	if r.Method != "GET" {
		if r.Header.Get("X-CSRF-Token") != s.CSRFToken {
			deny(w, "CSRF-атака заблокирована: неверный или отсутствующий токен", 403)
			return ""
		}
		if s.Role != "admin" {
			deny(w, "Доступ запрещён: нужна роль admin", 403)
			return ""
		}
	}
	return s.Role
}

func main() {
	http.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		var creds struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if json.NewDecoder(r.Body).Decode(&creds) != nil {
			deny(w, "Неверный JSON", 400)
			return
		}
		role := map[string]string{"admin": "admin", "user": "user"}[creds.Username]
		if role == "" || creds.Password != role {
			deny(w, "Неверный логин или пароль", 401)
			return
		}
		sid, csrf := token(), token()
		mu.Lock()
		sessions[sid] = Session{role, csrf}
		mu.Unlock()
		http.SetCookie(w, &http.Cookie{Name: "session_id", Value: sid, HttpOnly: true, Path: "/"})
		json.NewEncoder(w).Encode(map[string]string{"message": "Вход выполнен", "csrf_token": csrf})
	})

	http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		if check(w, r) == "" {
			return
		}
		if r.Method == "GET" {
			json.NewEncoder(w).Encode(users)
			return
		}
		var u User
		if json.NewDecoder(r.Body).Decode(&u) != nil {
			deny(w, "Неверный JSON", 400)
			return
		}
		mu.Lock()
		u.ID, nextID = nextID, nextID+1
		users = append(users, u)
		mu.Unlock()
		json.NewEncoder(w).Encode(u)
	})

	http.HandleFunc("/users/", func(w http.ResponseWriter, r *http.Request) {
		if check(w, r) == "" {
			return
		}
		id, _ := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/users/"))
		mu.Lock()
		defer mu.Unlock()

		for i, u := range users {
			if u.ID != id {
				continue
			}
			switch r.Method {
			case "GET":
				json.NewEncoder(w).Encode(u)
			case "PUT":
				json.NewDecoder(r.Body).Decode(&users[i])
				json.NewEncoder(w).Encode(users[i])
			case "DELETE":
				users = append(users[:i], users[i+1:]...)
				w.WriteHeader(204)
			default:
				deny(w, "Метод не разрешён", 405)
			}
			return
		}
		deny(w, "Не найден", 404)
	})

	http.ListenAndServe(":8081", nil)
}
