package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	defer conn.Close()

	fmt.Print("Введите сообщение: ")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	message := scanner.Text() + "\n"

	conn.Write([]byte(message))

	reader := bufio.NewReader(conn)
	response, _ := reader.ReadString('\n')
	fmt.Println("Ответ сервера:", response)
}