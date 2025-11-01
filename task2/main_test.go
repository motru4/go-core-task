package main

import (
	"testing"
)

func slicesEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestGenerateRandomSlice(t *testing.T) {
	// Test 1: Проверяем длину
	slice := generateRandomSlice(10)
	if len(slice) != 10 {
		t.Errorf("Ожидалась длина 10, получено %d", len(slice))
	}

	// Test 2: Проверяем, что при каждом вызове генерируются разные последовательности
	slice1 := generateRandomSlice(5)
	slice2 := generateRandomSlice(5)

	// Это не гарантирует, что они разные, но с большой вероятностью
	allSame := true
	for i := range slice1 {
		if slice1[i] != slice2[i] {
			allSame = false
			break
		}
	}
	if allSame && len(slice1) > 0 {
		t.Errorf("Сгенерированы одинаковые последовательности: %v и %v", slice1, slice2)
	}
}

func TestSliceExample(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{
			name:     "Смешанные числа",
			input:    []int{1, 2, 3, 4, 5, 6},
			expected: []int{2, 4, 6},
		},
		{
			name:     "Только четные",
			input:    []int{2, 4, 6, 8},
			expected: []int{2, 4, 6, 8},
		},
		{
			name:     "Только нечетные",
			input:    []int{1, 3, 5, 7},
			expected: []int{},
		},
		{
			name:     "Пустой слайс",
			input:    []int{},
			expected: []int{},
		},
		{
			name:     "С нулями",
			input:    []int{0, 1, 2, 0, 4},
			expected: []int{0, 2, 0, 4},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := sliceExample(tt.input)
			if !slicesEqual(result, tt.expected) {
				t.Errorf("sliceExample(%v) = %v, ожидалось %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestAddElements(t *testing.T) {
	tests := []struct {
		name     string
		slice    []int
		num      int
		expected []int
	}{
		{
			name:     "Добавление к непустому слайсу",
			slice:    []int{1, 2, 3},
			num:      4,
			expected: []int{1, 2, 3, 4},
		},
		{
			name:     "Добавление к пустому слайсу",
			slice:    []int{},
			num:      1,
			expected: []int{1},
		},
		{
			name:     "Добавление отрицательного числа",
			slice:    []int{1, 2},
			num:      -5,
			expected: []int{1, 2, -5},
		},
		{
			name:     "Добавление нуля",
			slice:    []int{1, 2, 3},
			num:      0,
			expected: []int{1, 2, 3, 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := addElements(tt.slice, tt.num)
			if !slicesEqual(result, tt.expected) {
				t.Errorf("addElements(%v, %d) = %v, ожидалось %v", tt.slice, tt.num, result, tt.expected)
			}
		})
	}
}

func TestCopySlice(t *testing.T) {
	tests := []struct {
		name  string
		slice []int
	}{
		{
			name:  "Обычный слайс",
			slice: []int{1, 2, 3, 4, 5},
		},
		{
			name:  "Пустой слайс",
			slice: []int{},
		},
		{
			name:  "С одним элементом",
			slice: []int{42},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := make([]int, len(tt.slice))
			copy(original, tt.slice)

			copied := copySlice(tt.slice)

			// Изменяем оригинал
			if len(tt.slice) > 0 {
				tt.slice[0] = 999
			}

			// Копия не должна измениться
			if !slicesEqual(copied, original) {
				t.Errorf("copySlice(%v): копия изменилась при изменении оригинала. Копия: %v, ожидалось: %v",
					original, copied, original)
			}

			// Проверяем, что это разные массивы в памяти
			if len(copied) > 0 && len(tt.slice) > 0 {
				if &copied[0] == &tt.slice[0] {
					t.Errorf("copySlice(%v): копия ссылается на тот же массив, что и оригинал", original)
				}
			}
		})
	}
}

func TestRemoveElement(t *testing.T) {
	tests := []struct {
		name        string
		slice       []int
		index       int
		expected    []int
		shouldPanic bool
	}{
		{
			name:     "Удаление из середины",
			slice:    []int{1, 2, 3, 4, 5},
			index:    2,
			expected: []int{1, 2, 4, 5},
		},
		{
			name:     "Удаление первого элемента",
			slice:    []int{1, 2, 3, 4, 5},
			index:    0,
			expected: []int{2, 3, 4, 5},
		},
		{
			name:     "Удаление последнего элемента",
			slice:    []int{1, 2, 3, 4, 5},
			index:    4,
			expected: []int{1, 2, 3, 4},
		},
		{
			name:     "Удаление из слайса с одним элементом",
			slice:    []int{42},
			index:    0,
			expected: []int{},
		},
		{
			name:     "Невалидный индекс (отрицательный)",
			slice:    []int{1, 2, 3},
			index:    -1,
			expected: []int{1, 2, 3}, // Должен вернуть оригинал
		},
		{
			name:     "Невалидный индекс (больше длины)",
			slice:    []int{1, 2, 3},
			index:    5,
			expected: []int{1, 2, 3}, // Должен вернуть оригинал
		},
		{
			name:     "Пустой слайс",
			slice:    []int{},
			index:    0,
			expected: []int{}, // Должен вернуть пустой слайс
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					if !tt.shouldPanic {
						t.Errorf("removeElement(%v, %d) вызвала панику: %v", tt.slice, tt.index, r)
					}
				}
			}()

			result := removeElement(tt.slice, tt.index)

			if !slicesEqual(result, tt.expected) {
				t.Errorf("removeElement(%v, %d) = %v, ожидалось %v",
					tt.slice, tt.index, result, tt.expected)
			}
		})
	}
}

// Дополнительные тесты для проверки корректности работы

func TestIntegration(t *testing.T) {
	// Интеграционный тест: последовательное применение функций
	original := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	// Фильтруем четные
	even := sliceExample(original)
	if !slicesEqual(even, []int{2, 4, 6, 8, 10}) {
		t.Errorf("Интеграционный тест: sliceExample не работает корректно")
	}

	// Добавляем элемент
	withExtra := addElements(even, 12)
	if !slicesEqual(withExtra, []int{2, 4, 6, 8, 10, 12}) {
		t.Errorf("Интеграционный тест: addElements не работает корректно")
	}

	// Копируем
	copied := copySlice(withExtra)
	if !slicesEqual(copied, withExtra) {
		t.Errorf("Интеграционный тест: copySlice не работает корректно")
	}

	// Удаляем элемент
	final := removeElement(copied, 2) // Удаляем 6
	if !slicesEqual(final, []int{2, 4, 8, 10, 12}) {
		t.Errorf("Интеграционный тест: removeElement не работает корректно")
	}
}

// Бенчмарк-тесты для проверки производительности

func BenchmarkGenerateRandomSlice(b *testing.B) {
	for i := 0; i < b.N; i++ {
		generateRandomSlice(100)
	}
}

func BenchmarkSliceExample(b *testing.B) {
	slice := generateRandomSlice(1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sliceExample(slice)
	}
}

func BenchmarkAddElements(b *testing.B) {
	slice := generateRandomSlice(100)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		addElements(slice, 42)
	}
}

func BenchmarkCopySlice(b *testing.B) {
	slice := generateRandomSlice(100)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		copySlice(slice)
	}
}

func BenchmarkRemoveElement(b *testing.B) {
	slice := generateRandomSlice(100)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		removeElement(slice, 50)
	}
}
