package main

import (
	"fmt"
	"net/http"

	"github.com/gorilla/websocket"
)

var clients = make(map[*websocket.Conn]bool)
var messages = make(chan string)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html")
	})
	http.HandleFunc("/ws", handleWebSocket)

	go sendMessages()

	fmt.Println("Сервер запущен на порту 8080")
	fmt.Println("Открой: http://localhost:8080")

	http.ListenAndServe(":8080", nil)
}

func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer ws.Close()

	clients[ws] = true
	fmt.Println("Клиент подключился")

	for {
		var msg string
		err := ws.ReadJSON(&msg)
		if err != nil {
			fmt.Println("Клиент отключился")
			delete(clients, ws)
			break
		}
		messages <- msg
	}
}

func sendMessages() {
	for {
		msg := <-messages
		for client := range clients {
			client.WriteJSON(msg)
		}
	}
}
