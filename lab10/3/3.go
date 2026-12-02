package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
)

func generateKeys() {

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		fmt.Println("Ошибка генерации ключа:", err)
		return
	}

	privBytes := x509.MarshalPKCS1PrivateKey(privateKey)
	privPem := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: privBytes,
	})
	os.WriteFile("private.pem", privPem, 0600)

	pubBytes := x509.MarshalPKCS1PublicKey(&privateKey.PublicKey)
	pubPem := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PUBLIC KEY",
		Bytes: pubBytes,
	})
	os.WriteFile("public.pem", pubPem, 0644)

	fmt.Println("Ключи успешно сгенерированы!")
	fmt.Println("Закрытый ключ сохранён в private.pem")
	fmt.Println("Открытый ключ сохранён в public.pem")
}

func loadPrivateKey() *rsa.PrivateKey {
	data, _ := os.ReadFile("private.pem")
	block, _ := pem.Decode(data)
	key, _ := x509.ParsePKCS1PrivateKey(block.Bytes)
	return key
}

func loadPublicKey() *rsa.PublicKey {
	data, _ := os.ReadFile("public.pem")
	block, _ := pem.Decode(data)
	key, _ := x509.ParsePKCS1PublicKey(block.Bytes)
	return key
}

func signMessage() {
	var message string
	fmt.Print("Введите сообщение для подписи: ")
	fmt.Scan(&message)

	privKey := loadPrivateKey()
	if privKey == nil {
		fmt.Println("Ошибка: Сначала сгенерируйте ключи (пункт 1).")
		return
	}

	hashed := sha256.Sum256([]byte(message))

	signature, err := rsa.SignPKCS1v15(rand.Reader, privKey, crypto.SHA256, hashed[:])
	if err != nil {
		fmt.Println("Ошибка подписи:", err)
		return
	}

	fmt.Printf("Сообщение: %s\n", message)
	fmt.Printf("Подпись (hex): %x\n", signature)
}

func verifySignature() {
	var message, sigHex string
	fmt.Print("Введите сообщение: ")
	fmt.Scan(&message)
	fmt.Print("Введите подпись (hex): ")
	fmt.Scan(&sigHex)

	var signature []byte
	_, err := fmt.Sscanf(sigHex, "%x", &signature)
	if err != nil {
		fmt.Println("Ошибка: неверный формат подписи.")
		return
	}

	pubKey := loadPublicKey()
	if pubKey == nil {
		fmt.Println("Ошибка: Сначала сгенерируйте ключи (пункт 1).")
		return
	}

	hashed := sha256.Sum256([]byte(message))

	err = rsa.VerifyPKCS1v15(pubKey, crypto.SHA256, hashed[:], signature)
	if err != nil {
		fmt.Println("ПОДПИСЬ НЕВЕРНА! Сообщение было изменено или подпись подделана.")
	} else {
		fmt.Println("ПОДПИСЬ ВЕРНА! Сообщение подлинное.")
	}
}

func main() {
	for {
		fmt.Println("\n=== АСИММЕТРИЧНОЕ ШИФРОВАНИЕ И ПОДПИСЬ ===")
		fmt.Println("1. Сгенерировать пару ключей (сохранить в файлы)")
		fmt.Println("2. Подписать сообщение (закрытым ключом)")
		fmt.Println("3. Проверить подпись (открытым ключом)")
		fmt.Println("0. Выход")
		fmt.Print("Выберите действие: ")

		var choice int
		fmt.Scan(&choice)

		switch choice {
		case 1:
			generateKeys()
		case 2:
			signMessage()
		case 3:
			verifySignature()
		case 0:
			return
		default:
			fmt.Println("Нет такого пункта.")
		}
	}
}
