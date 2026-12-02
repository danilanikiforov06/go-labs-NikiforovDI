package main

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
)

func main() {

	cert, err := tls.LoadX509KeyPair("client.crt", "client.key")
	if err != nil {
		fmt.Println("Ошибка загрузки сертификата клиента:", err)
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
		RootCAs:      caCertPool,
		ServerName:   "localhost",
	}

	conn, err := tls.Dial("tcp", "localhost:8443", config)
	if err != nil {
		fmt.Println("Ошибка подключения:", err)
		return
	}
	defer conn.Close()

	fmt.Println("Успешно подключились к серверу по TLS")

	fmt.Print("Введите сообщение: ")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	message := scanner.Text() + "\n"

	conn.Write([]byte(message))

	reader := bufio.NewReader(conn)
	response, _ := reader.ReadString('\n')
	fmt.Println("Ответ сервера:", response)
}
