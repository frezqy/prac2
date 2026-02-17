package main

import (
	"fmt"
	"io"
	"math/big"
	"os"
)

func hughesMITM(p, g *big.Int) bool {
	// 1. Генерация ключей абонентов
	xAlice := randomNumber(big.NewInt(2), new(big.Int).Sub(p, big.NewInt(2)))
	yBob := randomNumber(big.NewInt(2), new(big.Int).Sub(p, big.NewInt(2)))
	for gcd(yBob, new(big.Int).Sub(p, big.NewInt(1))).Cmp(big.NewInt(1)) != 0 {
		yBob = randomNumber(big.NewInt(2), new(big.Int).Sub(p, big.NewInt(2)))
	}

	// 2. Алиса вычисляет свой долговременный ключ
	kAlice := modularArith(g, xAlice, p)

	// 3. Боб вычисляет свой публичный ключ
	YBob := modularArith(g, yBob, p)

	// 4. Атака Евы (подготовка ключей)
	xEva := randomNumber(big.NewInt(2), new(big.Int).Sub(p, big.NewInt(2)))
	yEva := randomNumber(big.NewInt(2), new(big.Int).Sub(p, big.NewInt(2)))
	for gcd(yEva, new(big.Int).Sub(p, big.NewInt(1))).Cmp(big.NewInt(1)) != 0 {
		yEva = randomNumber(big.NewInt(2), new(big.Int).Sub(p, big.NewInt(2)))
	}

	// Ева создает свои ключи
	kEva := modularArith(g, xEva, p)
	YEva := modularArith(g, yEva, p)

	// 5. Вычисление ключей после атаки
	// Ключ Алисы и Евы
	XAliceToEva := modularArith(YEva, xAlice, p)
	zEva := extendedEuclidAlgorithm(new(big.Int).Sub(p, big.NewInt(1)), yEva)[2]
	if zEva.Cmp(big.NewInt(0)) < 0 {
		zEva.Add(zEva, new(big.Int).Sub(p, big.NewInt(1)))
	}
	sharedKeyAliceEva := modularArith(XAliceToEva, zEva, p)

	// Ключ Боба и Евы
	XEvaToBob := modularArith(YBob, xEva, p)
	zBob := extendedEuclidAlgorithm(new(big.Int).Sub(p, big.NewInt(1)), yBob)[2]
	if zBob.Cmp(big.NewInt(0)) < 0 {
		zBob.Add(zBob, new(big.Int).Sub(p, big.NewInt(1)))
	}
	sharedKeyBobEva := modularArith(XEvaToBob, zBob, p)

	// 6. Проверка успешности атаки
	if sharedKeyAliceEva.Cmp(kAlice) == 0 && sharedKeyBobEva.Cmp(kEva) == 0 {
		fmt.Println("[Законные участники]")
		fmt.Printf("Алиса (x = %s) k = %s\n", xAlice.String(), kAlice.String())
		fmt.Printf("Боб (y = %s) Y = %s\n", yBob.String(), YBob.String())
		fmt.Println("========================================")

		fmt.Println("[Атакующий]")
		fmt.Printf("Ева создала x_eva = %s, y_eva = %s\n", xEva.String(), yEva.String())
		fmt.Printf("k_eva = %s, Y_eva = %s\n", kEva.String(), YEva.String())
		fmt.Println("========================================")

		fmt.Println("[Результаты атаки]")
		fmt.Printf("Общий ключ Алиса-Ева: %s\n", sharedKeyAliceEva.String())
		fmt.Printf("Общий ключ Боб-Ева: %s\n", sharedKeyBobEva.String())
		fmt.Printf("Оригинальный ключ Алисы: %s\n", kAlice.String())
		fmt.Printf("Ключ Евы: %s\n", kEva.String())
		fmt.Println("========================================")

		ifile, err := os.Open("text/mitm_input.txt")
		if err != nil {
			fmt.Printf("Ошибка открытия файла: %v\n", err)
			return true
		}
		defer ifile.Close()

		ofile, err := os.Create("mitm_output.txt")
		if err != nil {
			fmt.Printf("Ошибка создания файла: %v\n", err)
			return true
		}
		defer ofile.Close()

		// Чтение исходного файла
		plaintextBytes, err := io.ReadAll(ifile)
		if err != nil {
			fmt.Printf("Ошибка чтения файла: %v\n", err)
			return true
		}
		plaintext := string(plaintextBytes)

		// Шифрование от имени Алисы (с перехваченным ключом)
		var ciphertext string
		fmt.Println("\n[Шифрование файла с ключом Алисы]")
		xorEncryptDecrypt(plaintext, &ciphertext, kAlice)
		ofile.WriteString("Зашифрованное сообщение Алисы:\n" + ciphertext + "\n")

		// Дешифрование Евой
		var deciphertext string
		fmt.Println("\n[Дешифрование файла Евой]")
		xorEncryptDecrypt(ciphertext, &deciphertext, sharedKeyAliceEva)
		ofile.WriteString("\nЕва расшифровала сообщение Алисы:\n" + deciphertext + "\n")

		// Подмена сообщения
		fakePlaintext := "Привет, Боб. Прости за такое внезапное сообщение, но нам нужно прекратить общение. Больше не пиши мне. Прощай"
		var fakeCiphertext string
		fmt.Println("\n[Подмена сообщения]")
		xorEncryptDecrypt(fakePlaintext, &fakeCiphertext, sharedKeyBobEva)
		ofile.WriteString("\nПодмененное зашифрованное сообщение:\n" + fakeCiphertext + "\n")

		// Боб получает подмененное сообщение
		var bobDecrypted string
		fmt.Println("\n[Боб получает подмененное сообщение]")
		xorEncryptDecrypt(fakeCiphertext, &bobDecrypted, kEva)
		ofile.WriteString("\nБоб расшифровал сообщение:\n" + bobDecrypted + "\n")

		return true
	}
	return false
}
