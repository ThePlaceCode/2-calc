package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Нужно создать приложение, которое

// Принимает операцию (AVG - среднее, SUM - сумму, MED - медиану)
// Принимает неограниченное число чисел через запятую (2, 10, 9)
// Разбивает строку чисел по запятым и затем делает расчёт в зависимости от операции выводя результат

func main() {
	// Считываем операцию
	var operation string
	fmt.Print("Введите операцию: ")
	fmt.Scan(&operation)

	if operation != "AVG" && operation != "SUM" && operation != "MED" {
		fmt.Println("Неизвестная операция")
		return
	}

	// Считываем числа
	var inputNumbers string
	fmt.Print("Введите числа через запятую: ")
	fmt.Scan(&inputNumbers)

	numbers, err := parseNumbers(inputNumbers)
	if err != nil {
		fmt.Println(err)
		return
	}

	if len(numbers) == 0 {
		fmt.Println("Список чисел пуст.")
		return
	}

	switch operation {
	case "AVG":
		result := calculateAvg(numbers)
		fmt.Printf("Среднее арифметическое: %.2f\n", result)
	case "SUM":
		result := calculateSum(numbers)
		fmt.Printf("Сумма: %.2f\n", result)
	case "MED":
		result := calculateMedian(numbers)
		fmt.Printf("Медиана: %.2f\n", result)
	}
}

func parseNumbers(inputNumbers string) ([]float64, error) {
	numbers := []float64{}
	parts := strings.Split(inputNumbers, ",")

	for _, value := range parts {
		trimmed := strings.TrimSpace(value)
		num, err := strconv.ParseFloat(trimmed, 64)
		if err != nil {
			return nil, fmt.Errorf("Неверный формат числа '%s': %v", trimmed, err)
		}

		numbers = append(numbers, num)
	}

	return numbers, nil
}

// Считаем среднее арифметическое
func calculateAvg(numbers []float64) float64 {
	var sum float64

	for _, value := range numbers {
		sum += value
	}

	avg := calculateSum(numbers) / float64(len(numbers))

	return avg
}

// Считаем сумму
func calculateSum(numbers []float64) float64 {
	var sum float64

	for _, value := range numbers {
		sum += value
	}

	return sum
}

// Считаем медиану
func calculateMedian(numbers []float64) float64 {
	sorted := make([]float64, len(numbers))
	copy(sorted, numbers)
	sort.Float64s(sorted)

	n := len(sorted)
	mid := n / 2

	if n%2 == 1 {
		// Нечетное количество: берем средний элемент
		return sorted[mid]
	}
	// Четное количество: среднее арифметическое двух центральных
	return (sorted[mid-1] + sorted[mid]) / 2.0
}
