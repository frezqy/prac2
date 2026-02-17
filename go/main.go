package main

import (
	"fmt"
	"os"
)

// Command представляет тип для выбора команды
type Command int

const (
	AxmodP Command = iota
	Euclid
	Fraction
	HughesCrypt
	HughesMITM
)

func TaskMenu() {
	fmt.Println("============= Меню заданий =============")
	fmt.Println("1. Сравнение по модулю простого числа (два алгоритма)")
	fmt.Println("2. Алгоритм Евклида для вычисления c*d(mod m) и взаимообратного числа d")
	fmt.Println("3. Представление числа в виде цепной дроби. Решение диофантова уравнения")
	fmt.Println("4. Реализация алгоритма Хьюза")
	fmt.Println("5. Симуляция атаки MITM на основе алгоритма Хьюза")
	fmt.Println("========================================")
}

func CommandChoice(input int) Command {
	if input >= 1 && input <= 5 {
		return Command(input - 1)
	} else {
		fmt.Println("Пожалуйста, введите корректное значение. Выходим...")
		os.Exit(1)
	}
	return Command(-1)
}

func main() {
	TaskMenu()
	fmt.Print("Ваш выбор: ")

	var userInput int
	_, err := fmt.Scan(&userInput)
	if err != nil {
		fmt.Printf("Ошибка ввода: %v\n", err)
		os.Exit(1)
	}

	userChoice := CommandChoice(userInput)

	switch userChoice {
	case AxmodP:
		AxModP()
	case Euclid:
		EuclidAlgo()
	case Fraction:
		ContinuedFraction()
	case HughesCrypt:
		Hughes()
	case HughesMITM:
		for {
			p, g, _, _ := GenerateKeys()
			if hughesMITM(p, g) {
				break
			}
		}
	default:
		os.Exit(1)
	}
}
