package main

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func main() {

	// Статус операций
	var operationStatus string
	var numbers = []int{}

	// Глобальный бесконечный цикл, который позволяет запустить заново всю программу если пользователь
	// введет нужный ответ в конце программы

	for {

		// Запускаем первый бесконечный цикл чтобы получить нужный статус
		for {
			fmt.Print("Введите нужный тип операции(SUM, AVG, MED): ")
			result, err := getOperationStatus()

			if err != nil {
				fmt.Println("Не корректный тип операции")
				fmt.Println("Попробуйте заново")

				// Перезапускаем цикл
				continue
			}

			operationStatus = result

			// Прирываем цикл и переходим к дальнейшему исполнению кода
			break
		}

		fmt.Println("Ваш статус операции ", operationStatus)

		// Запускаем следующий бесконечный цикл для получение коллекции чисел
		for {
			fmt.Print("Введите нужные числа: ")

			result, err := getNumbers()

			if err != nil {
				fmt.Println("Не корректный тип данных")
				fmt.Println("Попробуйте заново")

				// Перезапускаем цикл
				continue
			}

			numbers = result

			// Прирываем цикл и переходим к дальнейшему исполнению кода
			break
		}

		fmt.Println("Введенные вами числа", numbers)

		// В зависимости от статуса выводим результат выполнения функций расчета
		switch operationStatus {
		case "SUM":
			fmt.Println("Результат суммирования: ", getSum(numbers))
		case "AVG":
			fmt.Println("Результат вычисления среднего значения: ", getAverage(numbers))
		case "MED":
			fmt.Println("Результат вычесления медианны: ", getMedian(numbers))
		}

		// После получения результата запускаем опрос о продолжение програмыы

		var answer string
		fmt.Print("Хотите продолжить? (y/n): ")
		fmt.Scan(&answer)

		// Если ответ отличается от утвердительного ответа приведенного в нижний регмстр
		// то программа прервет глобальный цикл, что приведет к выходу из программы, если ответ

		// будет совпадать с утвердительным то программа перезапускается
		if strings.ToLower(answer) != "y" {

			// Прирывание глабального цикла
			break
		}
	}
}

// Функция получает от пользователя нужный статус, если нет, то возращает ошибку

func getOperationStatus() (string, error) {
	operations := [3]string{"SUM", "AVG", "MED"}
	var op string

	fmt.Scan(&op)

	for _, v := range operations {
		if op == v {
			return v, nil
		}

	}

	return "", errors.New("INCORECT_PARAM")
}

// Функция получает от пользователя ряд чисел и вносит их в слайс, потом возвращает слайс , или ошибку

func getNumbers() ([]int, error) {
	var numbersString string

	// Чилсла вносятся через запятую как одна строка
	fmt.Scan(&numbersString)

	// Строка разбивается по запятым на слайс
	list := strings.Split(numbersString, ",")

	numbers := []int{}

	for _, value := range list {
		// Приобразуем значение слайса лист, которые являются строкой в числа
		num, err := strconv.Atoi(value)

		if err != nil {
			fmt.Println("Ошибка при преобразовании строки:", err)
			return nil, errors.New("INCORECT_INT")
		}

		numbers = append(numbers, num)
	}

	return numbers, nil
}

// Функция получает слайл чисел и производит сложение
func getSum(numbers []int) int {
	var total int

	for _, n := range numbers {
		total += n
	}

	return total
}

// Функция рассчитвыет среднее число массива
func getAverage(numbers []int) float64 {

	// Создаем копию слайса, чтобы не менять исходный
	copyNumbers := make([]int, len(numbers))
	copy(copyNumbers, numbers)

	numbersLength := len(copyNumbers)
	total := getSum(numbers)

	return float64(total) / float64(numbersLength)
}

// Функция рассчитывает медианную
func getMedian(numbers []int) float64 {
	// Создаем копию слайса, чтобы не менять исходный
	copyNumbers := make([]int, len(numbers))
	copy(copyNumbers, numbers)
	numbersLength := len(copyNumbers)

	var median float64

	// Сортикруем нащу копию слайса
	sort.Ints(copyNumbers)

	if numbersLength%2 != 0 {
		median = float64(copyNumbers[numbersLength/2])
	} else {
		median = (float64(copyNumbers[numbersLength/2-1]) + float64(copyNumbers[numbersLength/2])/2.0)
	}

	return float64(median)

}
