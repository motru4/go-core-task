package main

import (
	"context"
	"testing"
	"time"
)

// TestRandomGenerator_Start проверяет запуск генератора и генерацию чисел
func TestRandomGenerator_Start(t *testing.T) {
	generator := NewRandomGenerator()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel() // Очистка ресурсов

	max := 100
	generator.Start(ctx, max)

	// Читаем несколько чисел и проверяем их диапазон
	for i := 0; i < 10; i++ {
		select {
		case num := <-generator.Channel():
			if num < 0 || num >= max {
				t.Errorf("Сгенерированное число %d вне диапазона [0, %d)", num, max)
			}
		case <-time.After(1 * time.Second):
			t.Fatal("Таймаут при чтении из канала генератора")
		}
	}
}

// TestRandomGenerator_ContextCancellation проверяет корректное завершение при отмене контекста
func TestRandomGenerator_ContextCancellation(t *testing.T) {
	generator := NewRandomGenerator()
	ctx, cancel := context.WithCancel(context.Background())

	max := 100
	generator.Start(ctx, max)

	// Читаем одно число для проверки работы
	select {
	case <-generator.Channel():
		// Число получено - генератор работает
	case <-time.After(1 * time.Second):
		t.Fatal("Генератор не производит числа")
	}

	// Отменяем контекст
	cancel()

	// Проверяем, что канал закрывается после отмены контекста
	select {
	case _, open := <-generator.Channel():
		if open {
			t.Error("Канал должен быть закрыт после отмены контекста")
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Таймаут при ожидании закрытия канала")
	}
}

// TestRandomGenerator_ContextTimeout проверяет завершение по таймауту контекста
func TestRandomGenerator_ContextTimeout(t *testing.T) {
	generator := NewRandomGenerator()

	// Создаем контекст с очень маленьким таймаутом
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
	defer cancel()

	max := 100
	generator.Start(ctx, max)

	// Даем время для запуска и завершения горутины
	time.Sleep(10 * time.Millisecond)

	// Проверяем, что канал закрыт
	select {
	case _, open := <-generator.Channel():
		if open {
			t.Error("Канал должен быть закрыт после таймаута контекста")
		}
	default:
		// Если канал не закрыт, это ошибка
		t.Error("Канал не закрыт после таймаута контекста")
	}
}

// TestGenerateNumbers проверяет работу удобной функции-обертки
func TestGenerateNumbers(t *testing.T) {
	tests := []struct {
		name      string
		count     int
		max       int
		timeout   time.Duration
		wantCount int
	}{
		{
			name:      "Успешная генерация 10 чисел",
			count:     10,
			max:       100,
			timeout:   1 * time.Second,
			wantCount: 10,
		},
		{
			name:      "Генерация 1 числа",
			count:     1,
			max:       50,
			timeout:   1 * time.Second,
			wantCount: 1,
		},
		{
			name:      "Некорректный count=0",
			count:     0,
			max:       100,
			timeout:   1 * time.Second,
			wantCount: 0,
		},
		{
			name:      "Некорректный max=0",
			count:     5,
			max:       0,
			timeout:   1 * time.Second,
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			numbers := GenerateNumbers(tt.count, tt.max, tt.timeout)

			if len(numbers) != tt.wantCount {
				t.Errorf("GenerateNumbers(%d, %d, %v) вернул %d чисел, ожидалось %d",
					tt.count, tt.max, tt.timeout, len(numbers), tt.wantCount)
			}

			// Проверяем диапазон сгенерированных чисел
			for i, num := range numbers {
				if num < 0 || num >= tt.max {
					t.Errorf("Число %d с индексом %d вне диапазона [0, %d)", num, i, tt.max)
				}
			}
		})
	}
}

// TestRandomGenerator_ConcurrentAccess проверяет работу в конкурентной среде
func TestRandomGenerator_ConcurrentAccess(t *testing.T) {
	generator := NewRandomGenerator()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	max := 100
	generator.Start(ctx, max)

	// Запускаем несколько горутин для чтения
	results := make(chan int, 20)
	done := make(chan bool)

	// 5 горутин, каждая читает по 4 числа
	for i := 0; i < 5; i++ {
		go func() {
			for j := 0; j < 4; j++ {
				select {
				case num := <-generator.Channel():
					results <- num
				case <-ctx.Done():
					return
				}
			}
			done <- true
		}()
	}

	// Ждем завершения всех горутин
	for i := 0; i < 5; i++ {
		<-done
	}

	close(results)

	// Проверяем результаты
	count := 0
	for num := range results {
		if num < 0 || num >= max {
			t.Errorf("Число %d вне диапазона [0, %d)", num, max)
		}
		count++
	}

	if count != 20 {
		t.Errorf("Ожидалось 20 чисел, получено %d", count)
	}
}

// TestRandomGenerator_RangeValidation проверяет корректность диапазона чисел
func TestRandomGenerator_RangeValidation(t *testing.T) {
	generator := NewRandomGenerator()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	max := 42 // Специфичное значение для теста
	generator.Start(ctx, max)

	// Генерируем много чисел и проверяем диапазон
	for i := 0; i < 1000; i++ {
		select {
		case num := <-generator.Channel():
			if num < 0 || num >= max {
				t.Fatalf("Число %d вне диапазона [0, %d)", num, max)
			}
		case <-time.After(1 * time.Second):
			t.Fatal("Таймаут при генерации чисел")
		}
	}
}

// TestRandomGenerator_ImmediateContextCancellation проверяет поведение при немедленной отмене контекста
func TestRandomGenerator_ImmediateContextCancellation(t *testing.T) {
	generator := NewRandomGenerator()

	// Создаем уже отмененный контекст
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	max := 100
	generator.Start(ctx, max)

	// Проверяем, что канал сразу закрыт
	select {
	case _, open := <-generator.Channel():
		if open {
			t.Error("Канал должен быть закрыт при запуске с отмененным контекстом")
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Таймаут при проверке закрытого канала")
	}
}

// Бенчмарк-тесты

// BenchmarkRandomGenerator_Throughput измеряет производительность генератора
func BenchmarkRandomGenerator_Throughput(b *testing.B) {
	generator := NewRandomGenerator()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	generator.Start(ctx, 1000)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		<-generator.Channel()
	}
}

// BenchmarkGenerateNumbers измеряет производительность функции-обертки
func BenchmarkGenerateNumbers(b *testing.B) {
	for i := 0; i < b.N; i++ {
		GenerateNumbers(100, 1000, time.Second)
	}
}

// BenchmarkRandomGenerator_Concurrent измеряет производительность при конкурентном доступе
func BenchmarkRandomGenerator_Concurrent(b *testing.B) {
	generator := NewRandomGenerator()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	generator.Start(ctx, 1000)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			<-generator.Channel()
		}
	})
}
