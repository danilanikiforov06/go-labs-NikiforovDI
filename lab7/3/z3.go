package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

var wg sync.WaitGroup // Считаем активные соединения

func main() {
	// Слушаем порт
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	defer listener.Close()

	fmt.Println("Сервер запущен на порту 8080")

	// Канал для завершения
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	// Канал для остановки accept
	acceptStop := make(chan struct{})

	// Запускаем принятие подключений в горутине
	go func() {
		for {
			select {
			case <-acceptStop:
				fmt.Println("Останавливаем принятие подключений...")
				return
			default:
				conn, err := listener.Accept()
				if err != nil {
					continue
				}
				wg.Add(1)
				go handleConnection(conn)
			}
		}
	}()

	// Ждём сигнал завершения
	<-stop
	fmt.Println("\nПолучен сигнал остановки...")

	// Закрываем listener и останавливаем accept
	listener.Close()
	close(acceptStop)

	// Ждём завершения всех соединений (максимум 5 секунд)
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		fmt.Println("Все соединения завершены")
	case <-time.After(5 * time.Second):
		fmt.Println("Таймаут, принудительное завершение")
	}

	fmt.Println("Сервер остановлен")
}

// Обработка одного клиента
func handleConnection(conn net.Conn) {
	defer wg.Done()
	defer conn.Close()

	fmt.Println("Клиент подключился:", conn.RemoteAddr())

	reader := bufio.NewReader(conn)
	message, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Ошибка чтения:", err)
		return
	}

	fmt.Printf("Получено: %s", message)
	conn.Write([]byte("Сообщение получено!\n"))

	fmt.Println("Клиент отключился:", conn.RemoteAddr())
}
