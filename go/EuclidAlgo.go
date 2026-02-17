package main

import (
	"fmt"
	"math/big"
)

// Поиск НОД
func gcd(a, b *big.Int) *big.Int {
	zero := big.NewInt(0)
	tempA := new(big.Int).Set(a)
	tempB := new(big.Int).Set(b)

	for tempB.Cmp(zero) != 0 {
		r := new(big.Int).Mod(tempA, tempB)
		tempA.Set(tempB)
		tempB.Set(r)
	}
	return tempA
}

// Расширенный алгоритм Евклида
// a*x + b*y = gcd
func extendedEuclidAlgorithm(a, b *big.Int) []*big.Int {
	zero := big.NewInt(0)
	one := big.NewInt(1)

	// Определяем какое число больше
	var u, v []*big.Int
	if a.Cmp(b) >= 0 {
		u = []*big.Int{new(big.Int).Set(a), one, zero}
		v = []*big.Int{new(big.Int).Set(b), zero, one}
	} else {
		u = []*big.Int{new(big.Int).Set(b), one, zero}
		v = []*big.Int{new(big.Int).Set(a), zero, one}
	}

	for v[0].Cmp(zero) != 0 {
		q := new(big.Int).Div(u[0], v[0])
		r := new(big.Int).Mod(u[0], v[0])

		t := make([]*big.Int, 3)
		t[0] = r
		t[1] = new(big.Int).Sub(u[1], new(big.Int).Mul(q, v[1]))
		t[2] = new(big.Int).Sub(u[2], new(big.Int).Mul(q, v[2]))

		u = v
		v = t
	}
	return u
}

// Проверка на взаимно простое
func checkCoprime(gcd *big.Int) bool {
	one := big.NewInt(1)
	return gcd.Cmp(one) == 0
}

func EuclidAlgo() {
	var cStr, mStr string
	fmt.Print("Введите значения для обратного элемента (c) и модуль (m): ")
	_, err := fmt.Scan(&cStr, &mStr)
	if err != nil {
		fmt.Printf("Ошибка ввода: %v\n", err)
		return
	}

	c := new(big.Int)
	m := new(big.Int)

	c.SetString(cStr, 10)
	m.SetString(mStr, 10)

	if m.Cmp(big.NewInt(0)) <= 0 {
		fmt.Println("Модуль m должен быть положительным числом")
		return
	}

	res := extendedEuclidAlgorithm(m, c)
	gcdVal := res[0]
	d := res[2]

	if !checkCoprime(gcdVal) {
		fmt.Println("Значения c и m не являются взаимно простыми.")
		return
	}

	if d.Cmp(big.NewInt(0)) < 0 {
		d.Add(d, m)
	}

	fmt.Printf("Поиск обратного элемента: %s^(-1) mod %s = %s\n", c.String(), m.String(), d.String())

	check := new(big.Int).Mul(c, d)
	check.Mod(check, m)
	fmt.Printf("Итого: %s * %s mod %s = %s\n", c.String(), d.String(), m.String(), check.String())

	if check.Cmp(big.NewInt(1)) != 0 {
		fmt.Println("Ошибка: результат не равен 1!")
	}
}
