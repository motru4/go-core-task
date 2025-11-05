package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// MergeChannels объединяет несколько каналов в один выходной канал с поддержкой контекста
// Использует небуферизированный канал для синхронной работы
func MergeChannels(ctx context.Context, channels ...<-chan int) <-chan int {
	out := make(chan int)

	if len(channels) == 0 {
		close(out)
		return out
	}

	var wg sync.WaitGroup

	// Функция для переноса данных из одного канала в выходной
	forward := func(ch <-chan int) {
		defer wg.Done() // Уменьшаем счетчик WaitGroup при завершении горутины

		for {
			select {
			case value, ok := <-ch:
				if !ok {
					// Входной канал закрыт - завершаем работу этой горутины
					return
				}
				// Пытаемся отправить значение в выходной канал
				// Используем select для немедленной реакции на отмену контекста
				select {
				case out <- value:
				case <-ctx.Done():
					// Контекст отменен - прекращаем работу
					return
				}
			case <-ctx.Done():
				// Контекст отменен - прекращаем работу
				return
			}
		}
	}

	// Добавляем в WaitGroup количество горутин, равное количеству каналов
	wg.Add(len(channels))

	// Запускаем горутину для каждого входного канала
	for _, ch := range channels {
		go forward(ch)
	}

	// Запускаем горутину для закрытия выходного канала после завершения всех горутин
	go func() {
		// Ждем завершения всех горутин, переносящих данные
		wg.Wait()
		// Закрываем выходной канал
		close(out)
	}()

	return out
}

// CreateChannel создает канал и заполняет его значениями из слайса
func CreateChannel(values []int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for _, v := range values {
			ch <- v
		}
	}()
	return ch
}

// CreateChannelWithDelay создает канал с задержкой между отправками
func CreateChannelWithDelay(values []int, delay time.Duration) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for _, v := range values {
			time.Sleep(delay)
			ch <- v
		}
	}()
	return ch
}

func main() {
	fmt.Println("=== Слияние N каналов в один с контекстом ===")

	// Пример 1: Простое слияние трех каналов
	fmt.Println("\n1. Слияние трех каналов:")
	ctx1, cancel1 := context.WithCancel(context.Background())
	defer cancel1() // Гарантируем отмену контекста при выходе

	ch1 := CreateChannel([]int{1, 2, 3})
	ch2 := CreateChannel([]int{4, 5, 6})
	ch3 := CreateChannel([]int{7, 8, 9})

	merged := MergeChannels(ctx1, ch1, ch2, ch3)

	fmt.Print("Результат слияния: ")
	for value := range merged {
		fmt.Printf("%d ", value)
	}
	fmt.Println()

	// Пример 2: Слияние с таймаутом
	fmt.Println("\n2. Слияние с таймаутом 10ms:")
	ctx2, cancel2 := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel2()

	// Создаем канал, который работает дольше таймаута
	slowCh := CreateChannelWithDelay([]int{10, 20, 30, 40, 50}, 3*time.Millisecond)
	mergedWithTimeout := MergeChannels(ctx2, slowCh)

	fmt.Print("Результат (не все успеют!): ")
	count := 0
	for value := range mergedWithTimeout {
		fmt.Printf("%d ", value)
		count++
	}
	fmt.Printf("\nУспели получить %d значений до таймаута\n", count)
}
