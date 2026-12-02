package main

import (
	"crypto/md5"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
)

func main() {
	for {
		fmt.Println("\n=== УТИЛИТА ХЭШИРОВАНИЯ ===")
		fmt.Println("1. Вычислить MD5")
		fmt.Println("2. Вычислить SHA-256")
		fmt.Println("3. Вычислить SHA-512")
		fmt.Println("4. Проверить целостность (сравнить строку и хэш)")
		fmt.Println("0. Выход")
		fmt.Print("Выберите действие: ")

		var choice int
		fmt.Scan(&choice)

		if choice == 0 {
			fmt.Println("Выход...")
			break
		}

		switch choice {
		case 1:
			hashMD5()
		case 2:
			hashSHA256()
		case 3:
			hashSHA512()
		case 4:
			checkIntegrity()
		default:
			fmt.Println("Нет такого пункта.")
		}
	}
}

func hashMD5() {
	fmt.Print("Введите строку: ")
	var input string
	fmt.Scan(&input)

	hash := md5.Sum([]byte(input))
	result := hex.EncodeToString(hash[:])

	fmt.Println("Хэш MD5:", result)
}

func hashSHA256() {
	fmt.Print("Введите строку: ")
	var input string
	fmt.Scan(&input)

	hash := sha256.Sum256([]byte(input))
	result := hex.EncodeToString(hash[:])

	fmt.Println("Хэш SHA-256:", result)
}

func hashSHA512() {
	fmt.Print("Введите строку: ")
	var input string
	fmt.Scan(&input)

	hash := sha512.Sum512([]byte(input))
	result := hex.EncodeToString(hash[:])

	fmt.Println("Хэш SHA-512:", result)
}

func checkIntegrity() {
	var input, expectedHash string

	fmt.Print("Введите исходную строку: ")
	fmt.Scan(&input)

	fmt.Print("Введите хэш (SHA-256), который нужно проверить: ")
	fmt.Scan(&expectedHash)

	hash := sha256.Sum256([]byte(input))
	actualHash := hex.EncodeToString(hash[:])

	fmt.Println("Вычисленный хэш:", actualHash)

	if actualHash == expectedHash {
		fmt.Println("Целостность подтверждена! Строка и хэш совпадают.")
	} else {
		fmt.Println("Целостность нарушена! Хэш не совпадает со строкой.")
	}
}
