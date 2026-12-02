package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Подготовка базы и очистка токенов перед каждым тестом
func setupTest() {
	// ВОТ ЭТА СТРОКА ПОДКЛЮЧАЕТ БАЗУ В ПАМЯТИ (без нее был nil pointer)
	setupDB(":memory:")

	db.Exec("DELETE FROM users") // Очищаем таблицу
	db.Exec("INSERT INTO users (name, age) VALUES ('Анна', 25)")

	// Очищаем старые токены и создаем тестовый
	activeTokens = make(map[string]bool)
	activeTokens["test-token"] = true
}

// Вспомогательная функция для добавления токена в запрос
func addToken(req *http.Request) {
	req.Header.Set("Authorization", "test-token")
}

// Тест 1: Проверка логина (выдача токена)
func TestLogin(t *testing.T) {
	setupTest()
	body := `{"username":"admin","password":"123"}`
	req := httptest.NewRequest("POST", "/login", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	loginHandler(w, req)

	if w.Code != 200 {
		t.Errorf("Ожидался код 200, получен %d", w.Code)
	}

	var res map[string]string
	json.Unmarshal(w.Body.Bytes(), &res)
	if res["token"] == "" {
		t.Error("Сервер не выдал токен")
	}
}

// Тест 2: Доступ без токена (должен быть 401)
func TestNoAuth(t *testing.T) {
	setupTest()
	req := httptest.NewRequest("GET", "/users", nil)
	w := httptest.NewRecorder()

	// Не добавляем токен!
	usersHandler(w, req)

	if w.Code != 401 {
		t.Errorf("Ожидался код 401 (Доступ запрещён), получен %d", w.Code)
	}
}

// Тест 3: GET /users (с токеном) — получение списка
func TestGetUsers(t *testing.T) {
	setupTest()
	req := httptest.NewRequest("GET", "/users", nil)
	addToken(req) // Добавляем токен
	w := httptest.NewRecorder()

	usersHandler(w, req)

	if w.Code != 200 {
		t.Errorf("Ожидался код 200, получен %d", w.Code)
	}

	var users []User
	json.Unmarshal(w.Body.Bytes(), &users)
	if len(users) != 1 || users[0].Name != "Анна" {
		t.Error("Список пользователей не совпадает с ожидаемым")
	}
}

// Тест 4: POST /users (с токеном) — добавление
func TestAddUser(t *testing.T) {
	setupTest()
	body := `{"name":"Петр","age":30}`
	req := httptest.NewRequest("POST", "/users", bytes.NewBufferString(body))
	addToken(req)
	w := httptest.NewRecorder()

	usersHandler(w, req)

	if w.Code != 201 {
		t.Errorf("Ожидался код 201, получен %d", w.Code)
	}
}

// Тест 5: POST /users с плохими данными (валидация)
func TestAddUserValidation(t *testing.T) {
	setupTest()
	// ВАЖНО: здесь английская буква A (1 байт), иначе len() считает ее за 2
	body := `{"name":"A","age":30}`
	req := httptest.NewRequest("POST", "/users", bytes.NewBufferString(body))
	addToken(req)
	w := httptest.NewRecorder()

	usersHandler(w, req)

	if w.Code != 400 {
		t.Errorf("Ожидался код 400 (Ошибка валидации), получен %d", w.Code)
	}
}

// Тест 6: PUT /users/1 (с токеном) — обновление
func TestUpdateUser(t *testing.T) {
	setupTest()
	body := `{"name":"Анна","age":26}`
	req := httptest.NewRequest("PUT", "/users/1", bytes.NewBufferString(body))
	addToken(req)
	w := httptest.NewRecorder()

	userHandler(w, req)

	if w.Code != 200 {
		t.Errorf("Ожидался код 200, получен %d", w.Code)
	}
}

// Тест 7: DELETE /users/1 (с токеном) — удаление
func TestDeleteUser(t *testing.T) {
	setupTest()
	req := httptest.NewRequest("DELETE", "/users/1", nil)
	addToken(req)
	w := httptest.NewRecorder()

	userHandler(w, req)

	if w.Code != 204 {
		t.Errorf("Ожидался код 204, получен %d", w.Code)
	}
}

// Тест 8: Неверный метод (PATCH)
func TestWrongMethod(t *testing.T) {
	setupTest()
	req := httptest.NewRequest("PATCH", "/users", nil)
	addToken(req)
	w := httptest.NewRecorder()

	usersHandler(w, req)

	if w.Code != 405 {
		t.Errorf("Ожидался код 405 (Метод не разрешён), получен %d", w.Code)
	}
}
