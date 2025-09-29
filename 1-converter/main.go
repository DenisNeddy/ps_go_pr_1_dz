package main

import (
	"errors"
	"fmt"
	"strconv"
)

func main() {
	var currentCurrency string
	var quantity float64
	var targetCurrency string

	rates := map[string]float64{
		"USD": 83.0,
		"RUB": 1.0,
		"EUR": 91.0,
	}

	for {
		fmt.Print("1. Ввод исходной валюты(USD, RUB, EUR): ")
		result, err := getCurrentCurrencyInput()

		if err != nil {
			fmt.Println("Не корректный тип Валюты")
			fmt.Println("Попробуйте ввести заново!")
			continue
		}

		currentCurrency = result
		break
	}

	for {
		fmt.Print("2. Ввод числа: ")

		result, err := getQuantityInput()

		if err != nil {
			fmt.Println("-------------------")
			fmt.Println("Введите правильный тип значения количества средств")
			fmt.Println("Пробуйте еще раз!")
			fmt.Println("-------------------")
		}

		quantity = result
		break
	}

	for {
		switch {
		case currentCurrency == "RUB":
			fmt.Print("3. Ввод целевой валюты(USD, EUR): ")
		case currentCurrency == "EUR":
			fmt.Print("3. Ввод целевой валюты(USD, RUB): ")
		default:
			fmt.Print("3. Ввод целевой валюты(RUB, EUR): ")
		}

		result, err := getCurrentCurrencyInput()

		if result == currentCurrency {
			fmt.Println("--------------------")
			fmt.Println("Желаемая валюта не должна совподать с текущей")
			fmt.Println("Попробуйте еще раз!")
			fmt.Println("--------------------")
			continue
		}

		if err != nil {
			fmt.Println("--------------------")
			fmt.Println("Не корректный тип Валюты")
			fmt.Println("Попробуйте еще раз!")
			fmt.Println("--------------------")
			continue
		}

		targetCurrency = result
		break

	}

	fmt.Printf("Результат конвертации: %.2f", calcCurrency(currentCurrency, quantity, targetCurrency, &rates))
	fmt.Print(" ", targetCurrency)

}

func getCurrentCurrencyInput() (string, error) {
	var currentCurrency string

	fmt.Print("Какая у Вас валюта сейчас? Введите: ")
	fmt.Scan(&currentCurrency)

	if currentCurrency == "EUR" || currentCurrency == "RUB" || currentCurrency == "USD" {
		return currentCurrency, nil
	}

	return "", errors.New("INCORECT_PARAM")
}

func getQuantityInput() (float64, error) {
	var quantity string

	fmt.Print("Введите сумму: ")
	fmt.Scan(&quantity)

	money, err := strconv.ParseFloat(quantity, 64)

	if err != nil {
		return 0.0, errors.New("INCORECT_QUANTITY")
	}

	return money, nil
}

func calcCurrency(currentCurrency string, quantity float64, targetCurrency string, rates *map[string]float64) float64 {
	rub := quantity * (*rates)[currentCurrency]
	return rub / (*rates)[targetCurrency]
}
