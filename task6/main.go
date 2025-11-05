package main

import (
	"context"
	"fmt"
	"math/rand"
	"time"
)

type RandomGenerator struct {
	output chan int
}

func NewRandomGenerator() *RandomGenerator {
	return &RandomGenerator{
		output: make(chan int),
	}
}

// Start запускает генератор случайных чисел в отдельной горутине
// Генератор работает до отмены контекста или завершения работы программы
// Параметры:
//   - ctx: контекст для управления временем жизни генератора
//   - max: верхняя граница диапазона (генерируются числа от 0 до max-1)
func (g *RandomGenerator) Start(ctx context.Context, max int) {
	go func() {
		// Гарантируем закрытие канала при выходе из горутины
		defer close(g.output)

		// Создаем новый источник случайных чисел с seed на основе текущего времени
		source := rand.NewSource(time.Now().UnixNano())
		random := rand.New(source)

		for {
			select {
			case <-ctx.Done():
				return
			default:
				num := random.Intn(max)

				// Пытаемся отправить число в канал
				// Используем select для немедленной реакции на отмену контекста
				select {
				case g.output <- num:
					// Число успешно отправлено в канал
					// Отправка блокируется, пока число не будет прочитано получателем
				case <-ctx.Done():
					// Контекст был отменен во время попытки отправки
					return
				}
			}
		}
	}()
}

// Channel возвращает канал только для чтения, из которого можно получать случайные числа
// Канал будет закрыт при остановке генератора (отмене контекста)
func (g *RandomGenerator) Channel() <-chan int {
	return g.output
}

// GenerateNumbers генерирует заданное количество случайных чисел используя контекст с таймаутом
// Это удобная обертка для простых случаев использования
// Параметры:
//   - count: количество чисел для генерации
//   - max: верхняя граница диапазона чисел
//   - timeout: максимальное время работы генератора
//
// Возвращает слайс сгенерированных чисел или пустой слайс при ошибке/таймауте
func GenerateNumbers(count int, max int, timeout time.Duration) []int {
	if count <= 0 || max <= 0 {
		return []int{}
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel() // Гарантируем освобождение ресурсов контекста

	generator := NewRandomGenerator()
	generator.Start(ctx, max)

	results := make([]int, 0, count)

	for i := 0; i < count; i++ {
		select {
		case num, ok := <-generator.Channel():
			if !ok {
				// Канал закрыт - генератор завершил работу
				return results
			}
			results = append(results, num)
		case <-ctx.Done():
			// Сработал таймаут или контекст отменен
			fmt.Printf("Генерация прервана: %v\n", ctx.Err())
			return results
		}
	}

	return results
}

func main() {
	fmt.Println("=== Генератор случайных ===")

	// Пример 1: Успешная генерация с таймаутом
	fmt.Println("\n1. Генерация 10 чисел с таймаутом 5 секунд:")
	numbers := GenerateNumbers(10, 100, 5*time.Second)
	fmt.Printf("Результат: %v\n", numbers)

	// Пример 2: Использование генератора напрямую с ручным управлением контекстом
	fmt.Println("\n2. Прямое использование генератора:")
	ctx, cancel := context.WithCancel(context.Background())
	generator := NewRandomGenerator()
	generator.Start(ctx, 50)

	fmt.Print("Первые 10 чисел: ")
Loop:
	for i := 0; i < 10; i++ {
		select {
		case num := <-generator.Channel():
			fmt.Printf("%d ", num)
		case <-ctx.Done():
			fmt.Println("\nКонтекст отменен")
			break Loop
		}
	}
	fmt.Println()

	// Останавливаем генератор через отмену контекста
	cancel()

	// Пример 3: Таймаут при генерации
	fmt.Println("\n3. Попытка генерации с очень малым таймаутом (1ms):")
	numbers = GenerateNumbers(10000, 1000, 1*time.Millisecond)
	fmt.Printf("Успели сгенерировать: %d чисел\n", len(numbers))
}
