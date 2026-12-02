package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
)

func main() {
	for {
		fmt.Println("\n=== AES ШИФРОВАНИЕ ===")
		fmt.Println("1. Зашифровать строку")
		fmt.Println("2. Расшифровать строку")
		fmt.Println("0. Выход")
		fmt.Print("Выберите действие: ")

		var choice int
		fmt.Scan(&choice)

		if choice == 0 {
			break
		}

		switch choice {
		case 1:
			encryptMenu()
		case 2:
			decryptMenu()
		default:
			fmt.Println("Нет такого пункта.")
		}
	}
}

func encryptMenu() {
	var text, key string
	fmt.Print("Введите строку для шифрования: ")
	fmt.Scan(&text)
	fmt.Print("Введите секретный ключ (минимум 16 символов): ")
	fmt.Scan(&key)

	keyBytes := []byte(key)
	if len(keyBytes) != 16 {
		fmt.Println("Ошибка: Ключ должен быть ровно 16 символов!")
		return
	}

	block, err := aes.NewCipher(keyBytes)
	if err != nil {
		fmt.Println("Ошибка создания шифра:", err)
		return
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		fmt.Println("Ошибка создания GCM:", err)
		return
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		fmt.Println("Ошибка генерации nonce:", err)
		return
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(text), nil)

	fmt.Println("Зашифрованные данные (сохраните их):", hex.EncodeToString(ciphertext))
}

func decryptMenu() {
	var encryptedHex, key string
	fmt.Print("Введите зашифрованную строку (из цифр и букв): ")
	fmt.Scan(&encryptedHex)
	fmt.Print("Введите секретный ключ: ")
	fmt.Scan(&key)

	keyBytes := []byte(key)
	if len(keyBytes) != 16 {
		fmt.Println("Ошибка: Ключ должен быть ровно 16 символов!")
		return
	}

	ciphertext, err := hex.DecodeString(encryptedHex)
	if err != nil {
		fmt.Println("Ошибка: неверный формат зашифрованной строки")
		return
	}

	block, err := aes.NewCipher(keyBytes)
	if err != nil {
		fmt.Println("Ошибка создания шифра:", err)
		return
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		fmt.Println("Ошибка создания GCM:", err)
		return
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		fmt.Println("Ошибка: строка слишком короткая")
		return
	}
	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]

	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		fmt.Println("Ошибка: Неверный ключ или данные повреждены!")
		return
	}

	fmt.Println("Расшифрованная строка:", string(plaintext))
}
