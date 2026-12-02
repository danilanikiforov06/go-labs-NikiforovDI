package main

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"os"
)

func main() {

	cert, err := tls.LoadX509KeyPair("server.crt", "server.key")
	if err != nil {
		fmt.Println("Ошибка загрузки сертификата сервера:", err)
		return
	}

	caCert, err := os.ReadFile("ca.crt")
	if err != nil {
		fmt.Println("Ошибка чтения CA:", err)
		return
	}
	caCertPool := x509.NewCertPool()
	caCertPool.AppendCertsFromPEM(caCert)

	config := &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientCAs:    caCertPool,
		ClientAuth:   tls.RequireAndVerifyClientCert,
	}

	listener, err := tls.Listen("tcp", ":8443", config)
	if err != nil {
		fmt.Println("Ошибка запуска:", err)
		return
	}
	defer listener.Close()

	fmt.Println("TLS Сервер запущен на порту 8443")

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	fmt.Println("Клиент подключился (TLS):", conn.RemoteAddr())

	reader := bufio.NewReader(conn)
	message, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Ошибка чтения:", err)
		return
	}

	fmt.Printf("Получено: %s", message)

	conn.Write([]byte("Сообщение получено через TLS!\n"))

	fmt.Println("Клиент отключился:", conn.RemoteAddr())
}
