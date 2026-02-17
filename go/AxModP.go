package main

import (
	"fmt"
	"math/big"
	"os"
)

// Проверка на простоту
func isPrime(n *big.Int) bool {
	if n.Cmp(big.NewInt(1)) <= 0 {
		return false
	}

	// Проверка делимости на 2 и 3
	two := big.NewInt(2)
	three := big.NewInt(3)
	zero := big.NewInt(0)

	if new(big.Int).Mod(n, two).Cmp(zero) == 0 {
		return n.Cmp(two) == 0
	}
	if new(big.Int).Mod(n, three).Cmp(zero) == 0 {
		return n.Cmp(three) == 0
	}

	// Проверка делителей до sqrt(n)
	sqrt := new(big.Int).Sqrt(n)
	i := big.NewInt(5)
	step := big.NewInt(2)

	for i.Cmp(sqrt) <= 0 {
		if new(big.Int).Mod(n, i).Cmp(zero) == 0 {
			return false
		}
		i.Add(i, step)
		if step.Cmp(big.NewInt(2)) == 0 {
			step.SetInt64(4)
		} else {
			step.SetInt64(2)
		}
	}

	return true
}

// Преобразование числа в двоичную строку
func decToBin(n *big.Int) string {
	if n.Cmp(big.NewInt(0)) == 0 {
		return "0"
	}

	binary := ""
	zero := big.NewInt(0)
	two := big.NewInt(2)
	one := big.NewInt(1)
	temp := new(big.Int).Set(n)

	for temp.Cmp(zero) > 0 {
		mod := new(big.Int).Mod(temp, two)
		if mod.Cmp(one) == 0 {
			binary = "1" + binary
		} else {
			binary = "0" + binary
		}
		temp.Div(temp, two)
	}

	return binary
}

// Малая теорема Ферма
func FermatTheory(power, modulo *big.Int) bool {
	if !isPrime(modulo) {
		return false
	}

	// power == modulo - 1
	modMinusOne := new(big.Int).Sub(modulo, big.NewInt(1))
	return power.Cmp(modMinusOne) == 0
}

// Возведение в степень по модулю
func modularArith(a, x, p *big.Int) *big.Int {
	if FermatTheory(x, p) {
		return big.NewInt(1)
	}
	if !isPrime(p) {
		fmt.Println("Введенное число p не является простым. Попробуйте снова")
		os.Exit(1)
	}

	result := big.NewInt(1)
	aMod := new(big.Int).Mod(a, p)
	tempX := new(big.Int).Set(x)
	tempA := new(big.Int).Set(aMod)

	zero := big.NewInt(0)
	one := big.NewInt(1)
	two := big.NewInt(2)

	for tempX.Cmp(zero) > 0 {
		// Если x нечетное
		if new(big.Int).Mod(tempX, two).Cmp(one) == 0 {
			result.Mul(result, tempA)
			result.Mod(result, p)
		}
		tempA.Mul(tempA, tempA)
		tempA.Mod(tempA, p)
		tempX.Rsh(tempX, 1) // x >>= 1
	}

	return result
}

// binaryMod возведение в степень по модулю через двоичное разложение
func binaryMod(a, x, p *big.Int) *big.Int {
	if !isPrime(p) {
		fmt.Println("Введенное число p не является простым. Попробуйте снова")
		os.Exit(1)
	}

	y := big.NewInt(1)
	s := new(big.Int).Set(a)

	binaryPower := decToBin(x)
	reversedBinary := reverseString(binaryPower)

	for i := 0; i < len(reversedBinary); i++ {
		if reversedBinary[i] == '1' {
			// y *= modularArith(s, 1, p)
			sMod := modularArith(s, big.NewInt(1), p)
			y.Mul(y, sMod)
		}
		// s *= modularArith(s, 1, p)
		sMod := modularArith(s, big.NewInt(1), p)
		s.Mul(s, sMod)
	}

	return new(big.Int).Mod(y, p)
}

func reverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// Вычисления a^x mod p
func AxModP() {
	var aStr, xStr, pStr string
	fmt.Print("Введите значения a, x, p для вычисления записи вида a^x (mod p): ")
	_, err := fmt.Scan(&aStr, &xStr, &pStr)
	if err != nil {
		fmt.Printf("Ошибка ввода: %v\n", err)
		return
	}

	a := new(big.Int)
	x := new(big.Int)
	p := new(big.Int)

	a.SetString(aStr, 10)
	x.SetString(xStr, 10)
	p.SetString(pStr, 10)

	modArith := modularArith(a, x, p)
	binArith := binaryMod(a, x, p)

	fmt.Printf("Результат сравнения по модулю: %s\n", modArith.String())
	fmt.Printf("Результат через разложения степени в двоичный вид: %s\n", binArith.String())
}
