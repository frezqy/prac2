package main

import (
	"crypto/rand"
	"fmt"
	"io"
	"math/big"
	"os"
)

// Разложение целого числа на простые множители
func primeFactors(n *big.Int) []*big.Int {
	factors := []*big.Int{}
	zero := big.NewInt(0)
	one := big.NewInt(1)
	two := big.NewInt(2)

	tempN := new(big.Int).Set(n)

	if new(big.Int).Mod(tempN, two).Cmp(zero) == 0 {
		factors = append(factors, two)
		for new(big.Int).Mod(tempN, two).Cmp(zero) == 0 {
			tempN.Div(tempN, two)
		}
	}

	i := big.NewInt(3)
	for new(big.Int).Mul(i, i).Cmp(tempN) <= 0 {
		if new(big.Int).Mod(tempN, i).Cmp(zero) == 0 {
			factors = append(factors, new(big.Int).Set(i))
			for new(big.Int).Mod(tempN, i).Cmp(zero) == 0 {
				tempN.Div(tempN, i)
			}
		}
		i.Add(i, two)
	}

	if tempN.Cmp(one) > 0 {
		factors = append(factors, tempN)
	}

	return factors
}

// Проверка на первообразность корня g по модулю p
func isPrimitiveRoot(g, p *big.Int) bool {
	if gcd(g, p).Cmp(big.NewInt(1)) != 0 {
		return false
	}

	m := new(big.Int).Sub(p, big.NewInt(1))
	factors := primeFactors(m)
	one := big.NewInt(1)

	for _, q := range factors {
		exp := new(big.Int).Div(m, q)
		if modularArith(g, exp, p).Cmp(one) == 0 {
			return false
		}
	}
	return true
}

// Генератор случайных чисел
func randomNumber(a, b *big.Int) *big.Int {
	rangeVal := new(big.Int).Sub(b, a)
	rangeVal.Add(rangeVal, big.NewInt(1))

	n, err := rand.Int(rand.Reader, rangeVal)
	if err != nil {
		panic(err)
	}
	return n.Add(n, a)
}

// Проверка на сильное простое число
func isStrongPrime(p *big.Int) bool {
	if !isPrime(p) {
		return false
	}

	temp := new(big.Int).Sub(p, big.NewInt(1))
	temp.Div(temp, big.NewInt(2))
	return isPrime(temp)
}

// Генерация ключей
func GenerateKeys() (*big.Int, *big.Int, *big.Int, *big.Int) {
	p := big.NewInt(0)
	g := big.NewInt(0)
	x := big.NewInt(0)
	y := big.NewInt(0)

	min := big.NewInt(1000)
	max := big.NewInt(0).Exp(big.NewInt(10), big.NewInt(9), nil)

	for {
		p = randomNumber(min, max)
		if isStrongPrime(p) {
			break
		}
	}

	pMinusTwo := new(big.Int).Sub(p, big.NewInt(2))
	for {
		g = randomNumber(big.NewInt(2), pMinusTwo)
		if isPrimitiveRoot(g, p) {
			break
		}
	}
	x = randomNumber(big.NewInt(2), pMinusTwo)

	for {
		y = randomNumber(big.NewInt(2), pMinusTwo)
		if gcd(y, new(big.Int).Sub(p, big.NewInt(1))).Cmp(big.NewInt(1)) == 0 && y.Cmp(new(big.Int).Div(new(big.Int).Sub(p, big.NewInt(1)), big.NewInt(2))) != 0 {
			break
		}
	}

	return p, g, x, y
}

// Реализация алгоритма Хьюза
func hughesAlgo(p, g, x, y *big.Int) *big.Int {
	k := modularArith(g, x, p)
	Y := modularArith(g, y, p)
	X := modularArith(Y, x, p)

	pMinusOne := new(big.Int).Sub(p, big.NewInt(1))
	euclidRes := extendedEuclidAlgorithm(pMinusOne, y)
	z := euclidRes[2]

	if z.Cmp(big.NewInt(0)) < 0 {
		z.Add(z, pMinusOne)
	}

	kPrime := modularArith(X, z, p)

	if k.Cmp(kPrime) != 0 {
		return big.NewInt(-1)
	}

	return k
}

// XOR-шифрование
func xorEncryptDecrypt(input string, output *string, key *big.Int) {
	keyByte := byte(new(big.Int).Mod(key, big.NewInt(256)).Int64())
	result := make([]byte, len(input))

	for i := 0; i < len(input); i++ {
		result[i] = input[i] ^ keyByte
	}
	*output = string(result)
}

func encrypt(p, g, x, y *big.Int, plaintext string, ciphertext *string, ofile *os.File) {
	key := hughesAlgo(p, g, x, y)
	if key.Cmp(big.NewInt(-1)) == 0 {
		return
	}

	fmt.Printf("Ключ шифрования: %s\n", key.String())

	xorEncryptDecrypt(plaintext, ciphertext, key)

	ofile.WriteString("Зашифрованное сообщение:\n")
	ofile.WriteString(*ciphertext + "\n")
}

func decrypt(p, g, x, y *big.Int, ciphertext string, deciphertext *string, ofile *os.File) {
	key := hughesAlgo(p, g, x, y)
	if key.Cmp(big.NewInt(-1)) == 0 {
		return
	}

	fmt.Printf("Ключ дешифрования: %s\n", key.String())

	xorEncryptDecrypt(ciphertext, deciphertext, key)

	ofile.WriteString("\nРасшифрованное сообщение:\n")
	ofile.WriteString(*deciphertext + "\n")
}

func Hughes() {
	p, g, x, y := GenerateKeys()

	for {
		p, g, x, y = GenerateKeys()
		if hughesAlgo(p, g, x, y).Cmp(big.NewInt(-1)) != 0 {
			break
		}
	}

	fmt.Printf("p: %s g: %s x: %s y: %s\n", p.String(), g.String(), x.String(), y.String())

	ifile, err := os.Open("text/hughes_input.txt")
	if err != nil {
		fmt.Printf("Ошибка открытия файла: %v\n", err)
		return
	}
	defer ifile.Close()

	ofile, err := os.Create("hughes_output.txt")
	if err != nil {
		fmt.Printf("Ошибка создания файла: %v\n", err)
		return
	}
	defer ofile.Close()

	plaintextBytes, err := io.ReadAll(ifile)
	if err != nil {
		fmt.Printf("Ошибка чтения файла: %v\n", err)
		return
	}
	plaintext := string(plaintextBytes)

	var ciphertext string
	encrypt(p, g, x, y, plaintext, &ciphertext, ofile)

	var deciphertext string
	decrypt(p, g, x, y, ciphertext, &deciphertext, ofile)

	fmt.Println("Алгоритм успешно завершил свою работу. Результат шифрования и дешифрования записан в файл hughes_output.txt")
}
