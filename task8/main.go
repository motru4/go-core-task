package main

import (
	"fmt"
	"time"
)

// CustomWaitGroup реализует аналог sync.WaitGroup с использованием семафора на каналах
// Семафор представлен каналом struct{}
type CustomWaitGroup struct {
	counter chan int      // Канал для хранения текущего счетчика
	sem     chan struct{} // Семафор для блокировки/разблокировки ожидающих горутин
}

// NewCustomWaitGroup создает новый экземпляр CustomWaitGroup
func NewCustomWaitGroup() *CustomWaitGroup {
	wg := &CustomWaitGroup{
		counter: make(chan int, 1),      // Буферизированный канал на 1 элемент для счетчика
		sem:     make(chan struct{}, 1), // Буферизированный канал на 1 элемент для семафора
	}
	wg.counter <- 0      // Инициализируем счетчик нулем
	wg.sem <- struct{}{} // Инициализируем семафор (разблокирован)
	return wg
}

// Add добавляет delta к счетчику WaitGroup
// Если счетчик становится отрицательным - вызывает панику
func (wg *CustomWaitGroup) Add(delta int) {
	// Захватываем семафор для атомарной операции
	<-wg.sem

	// Читаем текущее значение счетчика
	current := <-wg.counter

	// Вычисляем новое значение
	newValue := current + delta

	// Проверяем на отрицательное значение
	if newValue < 0 {
		// Восстанавливаем предыдущее состояние перед паникой
		wg.counter <- current
		wg.sem <- struct{}{}
		panic("negative WaitGroup counter")
	}

	// Записываем новое значение счетчика
	wg.counter <- newValue

	// Освобождаем семафор
	wg.sem <- struct{}{}

}

// Done уменьшает счетчик на 1
func (wg *CustomWaitGroup) Done() {
	wg.Add(-1)
}

// Wait блокируется до тех пор, пока счетчик не станет равным 0
func (wg *CustomWaitGroup) Wait() {
	// Бесконечный цикл проверки условия
	for {
		// Захватываем семафор для чтения счетчика
		<-wg.sem

		// Читаем текущее значение счетчика
		current := <-wg.counter

		// Если счетчик 0 - завершаем ожидание
		if current == 0 {
			wg.counter <- current // Возвращаем счетчик
			wg.sem <- struct{}{}  // Освобождаем семафор
			return
		}

		// Если счетчик не 0, возвращаем значения и ждем
		wg.counter <- current // Возвращаем счетчик
		wg.sem <- struct{}{}  // Освобождаем семафор

		// Короткая пауза чтобы не нагружать CPU
		time.Sleep(10 * time.Millisecond)
	}
}

// TryWait пытается проверить состояние без блокировки
// Возвращает true если счетчик равен 0, false в противном случае
func (wg *CustomWaitGroup) TryWait() bool {
	<-wg.sem
	current := <-wg.counter
	isZero := current == 0
	wg.counter <- current
	wg.sem <- struct{}{}
	return isZero
}

// GetCounter возвращает текущее значение счетчика (для тестирования)
func (wg *CustomWaitGroup) GetCounter() int {
	<-wg.sem
	current := <-wg.counter
	wg.counter <- current
	wg.sem <- struct{}{}
	return current
}

func main() {
	fmt.Println("=== Демонстрация CustomWaitGroup ===")

	// Пример 1: Базовое использование
	fmt.Println("\n1. Базовое использование:")
	wg1 := NewCustomWaitGroup()

	for i := 1; i <= 3; i++ {
		wg1.Add(1)
		go func(id int) {
			defer wg1.Done()
			fmt.Printf("Горутина %d начала работу\n", id)
			time.Sleep(time.Duration(id) * 100 * time.Millisecond)
			fmt.Printf("Горутина %d завершила работу\n", id)
		}(i)
	}

	fmt.Println("Ожидаем завершения всех горутин...")
	wg1.Wait()
	fmt.Println("Все горутины завершены!")

	// Пример 2: TryWait
	fmt.Println("\n2. Использование TryWait:")
	wg2 := NewCustomWaitGroup()
	wg2.Add(1)

	go func() {
		defer wg2.Done()
		time.Sleep(200 * time.Millisecond)
	}()

	// Периодически проверяем состояние
	for i := 0; i < 5; i++ {
		if wg2.TryWait() {
			fmt.Println("Счетчик достиг 0!")
			break
		} else {
			fmt.Printf("Попытка %d: счетчик не 0, текущее значение: %d\n", i+1, wg2.GetCounter())
		}
		time.Sleep(50 * time.Millisecond)
	}

	wg2.Wait()
	fmt.Println("Финальное ожидание завершено")

	// Пример 3: Несколько Add/Done
	fmt.Println("\n3. Несколько Add/Done:")
	wg3 := NewCustomWaitGroup()

	wg3.Add(2)
	wg3.Add(1) // Теперь счетчик = 3

	go func() {
		wg3.Done() // 3 -> 2
		wg3.Done() // 2 -> 1
		wg3.Done() // 1 -> 0 (разблокирует Wait)
	}()

	wg3.Wait()
	fmt.Println("Все операции Done выполнены")

	// Пример 4: Ошибка - отрицательный счетчик
	fmt.Println("\n4. Проверка на отрицательный счетчик:")
	wg4 := NewCustomWaitGroup()

	func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("Перехвачена паника: %v\n", r)
			}
		}()

		wg4.Done() // Вызовет панику, так как счетчик станет отрицательным
	}()
}
