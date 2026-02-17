package main

import (
	"fmt"
	"math/big"
)

// Представление числа в виде цепной дроби
func continuousFraction(a, b *big.Int) []*big.Int {
	res := []*big.Int{}
	zero := big.NewInt(0)

	tempA := new(big.Int).Set(a)
	tempB := new(big.Int).Set(b)

	for tempB.Cmp(zero) != 0 {
		q := new(big.Int).Div(tempA, tempB)
		r := new(big.Int).Mod(tempA, tempB)
		res = append(res, q)
		tempA.Set(tempB)
		tempB.Set(r)
	}
	return res
}

// Решение диофантова уравнения
func solveEquation(a, b, c *big.Int) {
	euclid := extendedEuclidAlgorithm(a, b)
	gcd := euclid[0]
	x := euclid[1]
	y := euclid[2]

	k := new(big.Int).Div(c, gcd)
	x.Mul(x, k)
	y.Mul(y, k)

	bDivGcd := new(big.Int).Div(b, gcd)
	aDivGcd := new(big.Int).Div(a, gcd)

	fmt.Printf("a = %s; b = %s\n", a.String(), b.String())
	fmt.Printf("{ x = %s + %s * k\n", x.String(), bDivGcd.String())
	fmt.Printf("{ y = %s - %s * k\n", y.String(), aDivGcd.String())
}

func ContinuedFraction() {
	fmt.Println("Вариант 5: 439a + 118b = 3")

	a := big.NewInt(439)
	b := big.NewInt(118)
	c := big.NewInt(3)

	test := continuousFraction(a, b)
	fmt.Print("Представление числа в виде цепной дроби: ")
	for _, elem := range test {
		fmt.Printf("%s ", elem.String())
	}
	fmt.Println("\n")

	fmt.Println("Решение уравнения в целых числах (Диофантово уравнение): ")
	solveEquation(a, b, c)
}
