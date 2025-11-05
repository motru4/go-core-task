package main

import (
	"testing"
	"time"
)

// TestProcessPipeline_Basic проверяет базовую функциональность конвейера
func TestProcessPipeline_Basic(t *testing.T) {
	input := make(chan uint8)
	output := ProcessPipeline(input)

	// Тестовые данные
	testCases := []struct {
		input  uint8
		expect float64
	}{
		{1, 1},     // 1³ = 1
		{2, 8},     // 2³ = 8
		{3, 27},    // 3³ = 27
		{10, 1000}, // 10³ = 1000
	}

	// Запускаем горутину для отправки тестовых данных
	go func() {
		defer close(input)
		for _, tc := range testCases {
			input <- tc.input
		}
	}()

	// Проверяем результаты
	for _, tc := range testCases {
		select {
		case result, ok := <-output:
			if !ok {
				t.Fatal("Канал закрыт преждевременно")
			}
			if result != tc.expect {
				t.Errorf("Для входного значения %d ожидалось %.0f, получено %.0f",
					tc.input, tc.expect, result)
			}
		case <-time.After(1 * time.Second):
			t.Fatal("Таймаут при чтении из канала")
		}
	}

	// Проверяем, что канал закрыт после обработки всех данных
	if _, ok := <-output; ok {
		t.Error("Выходной канал не закрыт после обработки всех данных")
	}
}

// TestProcessPipeline_EdgeCases проверяет граничные случаи
func TestProcessPipeline_EdgeCases(t *testing.T) {
	tests := []struct {
		name   string
		input  []uint8
		expect []float64
	}{
		{
			name:   "Нулевое значение",
			input:  []uint8{0},
			expect: []float64{0},
		},
		{
			name:   "Максимальное uint8",
			input:  []uint8{255},
			expect: []float64{16581375}, // 255³ = 16581375
		},
		{
			name:   "Пустая последовательность",
			input:  []uint8{},
			expect: []float64{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inputChan := GenerateNumbers(tt.input)
			outputChan := ProcessPipeline(inputChan)

			// Собираем результаты
			var results []float64
			for result := range outputChan {
				results = append(results, result)
			}

			// Проверяем длину
			if len(results) != len(tt.expect) {
				t.Errorf("Ожидалось %d результатов, получено %d",
					len(tt.expect), len(results))
				return
			}

			// Проверяем значения
			for i, expected := range tt.expect {
				if results[i] != expected {
					t.Errorf("Результат [%d]: ожидалось %.0f, получено %.0f",
						i, expected, results[i])
				}
			}
		})
	}
}

// TestProcessPipeline_Concurrent проверяет работу в конкурентной среде
func TestProcessPipeline_Concurrent(t *testing.T) {
	input := make(chan uint8)
	output := ProcessPipeline(input)

	const numItems = 100

	// Горутина для отправки данных
	go func() {
		for i := uint8(0); i < numItems; i++ {
			input <- i
		}
		close(input)
	}()

	// Читаем и проверяем результаты
	count := 0
	for result := range output {
		expected := float64(count) * float64(count) * float64(count)
		if result != expected {
			t.Errorf("Для значения %d ожидалось %.0f, получено %.0f",
				count, expected, result)
		}
		count++
	}

	if count != numItems {
		t.Errorf("Ожидалось %d элементов, получено %d", numItems, count)
	}
}

// TestProcessPipeline_Order проверяет сохранение порядка элементов
func TestProcessPipeline_Order(t *testing.T) {
	// Создаем последовательность чисел
	numbers := []uint8{5, 3, 8, 1, 9}
	inputChan := GenerateNumbers(numbers)
	outputChan := ProcessPipeline(inputChan)

	// Ожидаемые результаты (в том же порядке)
	expected := []float64{125, 27, 512, 1, 729}

	var results []float64
	for result := range outputChan {
		results = append(results, result)
	}

	// Проверяем порядок и значения
	if len(results) != len(expected) {
		t.Fatalf("Ожидалось %d результатов, получено %d", len(expected), len(results))
	}

	for i, exp := range expected {
		if results[i] != exp {
			t.Errorf("Позиция %d: ожидалось %.0f, получено %.0f", i, exp, results[i])
		}
	}
}

// TestProcessPipeline_ChannelClose проверяет корректное закрытие каналов
func TestProcessPipeline_ChannelClose(t *testing.T) {
	input := make(chan uint8)
	output := ProcessPipeline(input)

	// Закрываем входной канал без отправки данных
	close(input)

	// Выходной канал должен быть закрыт
	select {
	case _, ok := <-output:
		if ok {
			t.Error("Выходной канал должен быть закрыт после закрытия входного")
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Таймаут при проверке закрытия канала")
	}
}

// TestProcessPipeline_Precision проверяет точность вычислений с float64
func TestProcessPipeline_Precision(t *testing.T) {
	input := make(chan uint8)
	output := ProcessPipeline(input)

	testCases := []struct {
		input  uint8
		expect float64
	}{
		{10, 1000},
		{11, 1331},
		{12, 1728},
	}

	go func() {
		defer close(input)
		for _, tc := range testCases {
			input <- tc.input
		}
	}()

	for _, tc := range testCases {
		result := <-output
		if result != tc.expect {
			t.Errorf("Для %d: ожидалось %.0f, получено %.0f",
				tc.input, tc.expect, result)
		}
	}
}

// TestGenerateNumbers проверяет функцию генерации чисел
func TestGenerateNumbers(t *testing.T) {
	numbers := []uint8{1, 2, 3, 4, 5}
	ch := GenerateNumbers(numbers)

	var results []uint8
	for num := range ch {
		results = append(results, num)
	}

	if len(results) != len(numbers) {
		t.Errorf("Ожидалось %d чисел, получено %d", len(numbers), len(results))
	}

	for i, expected := range numbers {
		if results[i] != expected {
			t.Errorf("Позиция %d: ожидалось %d, получено %d", i, expected, results[i])
		}
	}
}

// TestGenerateNumbers_Empty проверяет генерацию пустой последовательности
func TestGenerateNumbers_Empty(t *testing.T) {
	ch := GenerateNumbers([]uint8{})

	// Канал должен быть сразу закрыт
	select {
	case _, ok := <-ch:
		if ok {
			t.Error("Канал должен быть закрыт для пустой последовательности")
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Таймаут при проверке пустой последовательности")
	}
}

// Бенчмарк-тесты

// BenchmarkProcessPipeline измеряет производительность конвейера
func BenchmarkProcessPipeline(b *testing.B) {
	for i := 0; i < b.N; i++ {
		input := make(chan uint8)
		output := ProcessPipeline(input)

		go func() {
			defer close(input)
			for j := uint8(0); j < 255; j++ {
				input <- j
			}
		}()

		// Читаем все результаты
		for range output {
		}
	}
}

// BenchmarkProcessPipeline_Concurrent измеряет производительность при конкурентном доступе
func BenchmarkProcessPipeline_Concurrent(b *testing.B) {
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			input := make(chan uint8)
			output := ProcessPipeline(input)

			go func() {
				defer close(input)
				input <- 10
				input <- 20
				input <- 30
			}()

			for range output {
			}
		}
	})
}

// BenchmarkGenerateNumbers измеряет производительность генерации чисел
func BenchmarkGenerateNumbers(b *testing.B) {
	numbers := make([]uint8, 1000)
	for i := range numbers {
		numbers[i] = uint8(i % 256)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ch := GenerateNumbers(numbers)
		for range ch {
		}
	}
}
