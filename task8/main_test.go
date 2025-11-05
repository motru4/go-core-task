package main

import (
	"sync"
	"testing"
	"time"
)

// TestNewCustomWaitGroup проверяет создание новой WaitGroup
func TestNewCustomWaitGroup(t *testing.T) {
	wg := NewCustomWaitGroup()

	if wg == nil {
		t.Fatal("NewCustomWaitGroup() вернул nil")
	}

	// Проверяем что счетчик инициализирован нулем
	if counter := wg.GetCounter(); counter != 0 {
		t.Errorf("Новая WaitGroup должна иметь счетчик 0, но имеет %d", counter)
	}
}

// TestCustomWaitGroup_Add проверяет метод Add
func TestCustomWaitGroup_Add(t *testing.T) {
	wg := NewCustomWaitGroup()

	// Тест положительного добавления
	wg.Add(3)
	if counter := wg.GetCounter(); counter != 3 {
		t.Errorf("После Add(3) счетчик должен быть 3, но равен %d", counter)
	}

	// Тест отрицательного добавления
	wg.Add(-2)
	if counter := wg.GetCounter(); counter != 1 {
		t.Errorf("После Add(-2) счетчик должен быть 1, но равен %d", counter)
	}
}

// TestCustomWaitGroup_Add_NegativePanic проверяет панику при отрицательном счетчике
func TestCustomWaitGroup_Add_NegativePanic(t *testing.T) {
	wg := NewCustomWaitGroup()

	defer func() {
		if r := recover(); r == nil {
			t.Error("Ожидалась паника при отрицательном счетчике")
		}
	}()

	wg.Add(-1) // Должно вызвать панику
}

// TestCustomWaitGroup_Done проверяет метод Done
func TestCustomWaitGroup_Done(t *testing.T) {
	wg := NewCustomWaitGroup()

	wg.Add(2)
	wg.Done()

	if counter := wg.GetCounter(); counter != 1 {
		t.Errorf("После Add(2) и Done() счетчик должен быть 1, но равен %d", counter)
	}

	wg.Done()
	if counter := wg.GetCounter(); counter != 0 {
		t.Errorf("После второго Done() счетчик должен быть 0, но равен %d", counter)
	}
}

// TestCustomWaitGroup_Wait_Basic проверяет базовую функциональность Wait
func TestCustomWaitGroup_Wait_Basic(t *testing.T) {
	wg := NewCustomWaitGroup()

	// Запускаем горутину, которая уменьшит счетчик
	wg.Add(1)
	go func() {
		defer wg.Done()
		time.Sleep(10 * time.Millisecond)
	}()

	// Wait должен заблокироваться и дождаться завершения
	done := make(chan bool)
	go func() {
		wg.Wait()
		done <- true
	}()

	select {
	case <-done:
		// Успех - Wait разблокировался
	case <-time.After(100 * time.Millisecond):
		t.Error("Wait не разблокировался после завершения горутины")
	}
}

// TestCustomWaitGroup_Wait_AlreadyZero проверяет Wait при уже нулевом счетчике
func TestCustomWaitGroup_Wait_AlreadyZero(t *testing.T) {
	wg := NewCustomWaitGroup()

	// Wait должен немедленно завершиться при счетчике 0
	done := make(chan bool)
	go func() {
		wg.Wait()
		done <- true
	}()

	select {
	case <-done:
		// Успех - Wait немедленно завершился
	case <-time.After(10 * time.Millisecond):
		t.Error("Wait не завершился немедленно при счетчике 0")
	}
}

// TestCustomWaitGroup_Wait_MultipleGoroutines проверяет ожидание нескольких горутин
func TestCustomWaitGroup_Wait_MultipleGoroutines(t *testing.T) {
	wg := NewCustomWaitGroup()
	const goroutinesCount = 5

	wg.Add(goroutinesCount)

	// Запускаем несколько горутин
	for i := 0; i < goroutinesCount; i++ {
		go func(id int) {
			defer wg.Done()
			time.Sleep(time.Duration(id) * 10 * time.Millisecond)
		}(i)
	}

	// Wait должен дождаться всех
	done := make(chan bool)
	go func() {
		wg.Wait()
		done <- true
	}()

	select {
	case <-done:
		// Успех
		if counter := wg.GetCounter(); counter != 0 {
			t.Errorf("После Wait счетчик должен быть 0, но равен %d", counter)
		}
	case <-time.After(200 * time.Millisecond):
		t.Error("Wait не разблокировался после завершения всех горутин")
	}
}

// TestCustomWaitGroup_ConcurrentUsage проверяет конкурентное использование
func TestCustomWaitGroup_ConcurrentUsage(t *testing.T) {
	wg := NewCustomWaitGroup()
	const operations = 100

	var wgStandard sync.WaitGroup
	wgStandard.Add(operations * 2) // Add и Wait

	// Конкурентные Add
	for i := 0; i < operations; i++ {
		go func() {
			defer wgStandard.Done()
			wg.Add(1)
		}()
	}

	// Конкурентные Done
	for i := 0; i < operations; i++ {
		go func() {
			defer wgStandard.Done()
			wg.Done()
		}()
	}

	wgStandard.Wait()

	// После всех операций счетчик должен быть 0
	if counter := wg.GetCounter(); counter != 0 {
		t.Errorf("После всех конкурентных операций счетчик должен быть 0, но равен %d", counter)
	}
}

// TestCustomWaitGroup_TryWait проверяет метод TryWait
func TestCustomWaitGroup_TryWait(t *testing.T) {
	wg := NewCustomWaitGroup()

	// При создании TryWait должен возвращать true
	if !wg.TryWait() {
		t.Error("TryWait() должен возвращать true для новой WaitGroup")
	}

	// После Add TryWait должен возвращать false
	wg.Add(1)
	if wg.TryWait() {
		t.Error("TryWait() должен возвращать false при счетчике > 0")
	}

	// После Done TryWait должен снова возвращать true
	wg.Done()
	if !wg.TryWait() {
		t.Error("TryWait() должен возвращать true после Done()")
	}
}

// TestCustomWaitGroup_ComplexScenario проверяет сложный сценарий использования
func TestCustomWaitGroup_ComplexScenario(t *testing.T) {
	wg := NewCustomWaitGroup()

	// Симуляция сложного workflow
	wg.Add(2)
	wg.Add(1) // Счетчик = 3

	go func() {
		wg.Done() // 3 -> 2
	}()

	go func() {
		time.Sleep(5 * time.Millisecond)
		wg.Done() // 2 -> 1
	}()

	go func() {
		time.Sleep(10 * time.Millisecond)
		wg.Done() // 1 -> 0
	}()

	// Wait должен дождаться всех
	done := make(chan bool)
	go func() {
		wg.Wait()
		done <- true
	}()

	select {
	case <-done:
		// Успех
		if counter := wg.GetCounter(); counter != 0 {
			t.Errorf("После Wait счетчик должен быть 0, но равен %d", counter)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Wait не разблокировался в сложном сценарии")
	}
}

// TestCustomWaitGroup_MultipleWaiters проверяет несколько ожидающих горутин
func TestCustomWaitGroup_MultipleWaiters(t *testing.T) {
	wg := NewCustomWaitGroup()
	const waitersCount = 3

	wg.Add(1)

	waitersDone := make(chan bool, waitersCount)

	// Запускаем несколько горутин, ожидающих Wait
	for i := 0; i < waitersCount; i++ {
		go func(id int) {
			wg.Wait()
			waitersDone <- true
		}(i)
	}

	// Разблокируем всех
	wg.Done()

	// Все ожидающие должны разблокироваться
	for i := 0; i < waitersCount; i++ {
		select {
		case <-waitersDone:
			// Успех
		case <-time.After(100 * time.Millisecond):
			t.Errorf("Ожидающая горутина %d не разблокировалась", i)
		}
	}
}

// TestCustomWaitGroup_GetCounter проверяет метод GetCounter
func TestCustomWaitGroup_GetCounter(t *testing.T) {
	wg := NewCustomWaitGroup()

	// Начальное значение
	if wg.GetCounter() != 0 {
		t.Error("Начальное значение счетчика должно быть 0")
	}

	// После Add
	wg.Add(5)
	if wg.GetCounter() != 5 {
		t.Error("После Add(5) счетчик должен быть 5")
	}

	// После Done
	wg.Done()
	if wg.GetCounter() != 4 {
		t.Error("После Done() счетчик должен быть 4")
	}
}

// Бенчмарк-тесты

// BenchmarkCustomWaitGroup_AddDone измеряет производительность Add/Done
func BenchmarkCustomWaitGroup_AddDone(b *testing.B) {
	wg := NewCustomWaitGroup()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		wg.Add(1)
		wg.Done()
	}
}

// BenchmarkCustomWaitGroup_Wait измеряет производительность Wait при нулевом счетчике
func BenchmarkCustomWaitGroup_Wait(b *testing.B) {
	wg := NewCustomWaitGroup()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		wg.Wait()
	}
}

// BenchmarkCustomWaitGroup_ConcurrentAddDone измеряет производительность при конкурентном доступе
func BenchmarkCustomWaitGroup_ConcurrentAddDone(b *testing.B) {
	wg := NewCustomWaitGroup()
	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			wg.Add(1)
			wg.Done()
		}
	})
}
