package main

import (
	"fmt"
	"time"
)

// ProcessPipeline создает конвейер обработки чисел:
// inputChan (uint8) → преобразование в float64 → возведение в куб → outputChan (float64)
func ProcessPipeline(inputChan <-chan uint8) <-chan float64 {
	outputChan := make(chan float64)

	go func() {
		defer close(outputChan) // Гарантируем закрытие выходного канала

		for num := range inputChan {
			// Преобразуем uint8 в float64 и возводим в куб
			numFloat := float64(num)
			result := numFloat * numFloat * numFloat
			outputChan <- result
		}
	}()

	return outputChan
}

// GenerateNumbers генерирует последовательность чисел и отправляет в канал
func GenerateNumbers(numbers []uint8) <-chan uint8 {
	ch := make(chan uint8)

	go func() {
		defer close(ch)
		for _, num := range numbers {
			ch <- num
		}
	}()

	return ch
}

// GenerateNumbersWithDelay генерирует числа с задержкой
func GenerateNumbersWithDelay(numbers []uint8, delay time.Duration) <-chan uint8 {
	ch := make(chan uint8)

	go func() {
		defer close(ch)
		for _, num := range numbers {
			time.Sleep(delay)
			ch <- num
		}
	}()

	return ch
}

func main() {
	fmt.Println("=== Конвейер обработки чисел ===")

	// Пример 1: Базовый конвейер
	fmt.Println("\n1. Базовый конвейер:")
	inputNumbers := []uint8{1, 2, 3, 4, 5}
	inputChan := GenerateNumbers(inputNumbers)
	outputChan := ProcessPipeline(inputChan)

	fmt.Print("Входные числа (uint8): ")
	for _, num := range inputNumbers {
		fmt.Printf("%d ", num)
	}

	fmt.Print("\nРезультаты (float64, возведенные в куб): ")
	for result := range outputChan {
		fmt.Printf("%.0f ", result)
	}
	fmt.Println()

	// Пример 2: Конвейер с задержкой (демонстрация потоковой обработки)
	fmt.Println("\n2. Конвейер с задержкой (потоковая обработка):")
	slowInputChan := GenerateNumbersWithDelay([]uint8{10, 20, 30}, 1000*time.Millisecond)
	slowOutputChan := ProcessPipeline(slowInputChan)

	fmt.Println("Обработка с задержкой 1000ms:")
	for result := range slowOutputChan {
		fmt.Printf("Получен результат: %.0f\n", result)
	}
}
