package main

import (
	"fmt"
	"testing"
)

// Вспомогательная функция для сравнения двух слайсов строк
func stringSlicesEqual(a, b []string) bool {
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

func TestDifference(t *testing.T) {
	tests := []struct {
		name     string
		slice1   []string
		slice2   []string
		expected []string
	}{
		{
			name:     "Пример из задания",
			slice1:   []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"},
			slice2:   []string{"banana", "date", "fig"},
			expected: []string{"apple", "cherry", "43", "lead", "gno1"},
		},
		{
			name:     "Оба слайса пустые",
			slice1:   []string{},
			slice2:   []string{},
			expected: []string{},
		},
		{
			name:     "Первый слайс пустой",
			slice1:   []string{},
			slice2:   []string{"a", "b", "c"},
			expected: []string{},
		},
		{
			name:     "Второй слайс пустой",
			slice1:   []string{"a", "b", "c"},
			slice2:   []string{},
			expected: []string{"a", "b", "c"},
		},
		{
			name:     "Все элементы совпадают",
			slice1:   []string{"apple", "banana", "cherry"},
			slice2:   []string{"apple", "banana", "cherry"},
			expected: []string{},
		},
		{
			name:     "Ничего не совпадает",
			slice1:   []string{"x", "y", "z"},
			slice2:   []string{"a", "b", "c"},
			expected: []string{"x", "y", "z"},
		},
		{
			name:     "Частичное совпадение",
			slice1:   []string{"1", "2", "3", "4", "5"},
			slice2:   []string{"2", "4", "6"},
			expected: []string{"1", "3", "5"},
		},
		{
			name:     "Дубликаты в первом слайсе",
			slice1:   []string{"a", "b", "a", "c", "b"},
			slice2:   []string{"a", "c"},
			expected: []string{"b", "b"},
		},
		{
			name:     "Дубликаты во втором слайсе",
			slice1:   []string{"a", "b", "c"},
			slice2:   []string{"a", "a", "b", "b"},
			expected: []string{"c"},
		},
		{
			name:     "Разный регистр",
			slice1:   []string{"Apple", "banana", "CHERRY"},
			slice2:   []string{"apple", "BANANA", "cherry"},
			expected: []string{"Apple", "banana", "CHERRY"},
		},
		{
			name:     "Специальные символы и числа",
			slice1:   []string{"hello!", "123", "test@mail", "word with spaces"},
			slice2:   []string{"123", "word with spaces"},
			expected: []string{"hello!", "test@mail"},
		},
		{
			name:     "Второй слайс содержит лишние элементы",
			slice1:   []string{"a", "b", "c"},
			slice2:   []string{"a", "b", "c", "d", "e", "f"},
			expected: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Difference(tt.slice1, tt.slice2)
			if !stringSlicesEqual(result, tt.expected) {
				t.Errorf("Difference(%v, %v) = %v, ожидалось %v",
					tt.slice1, tt.slice2, result, tt.expected)
			}
		})
	}
}

func TestDifference_OrderPreservation(t *testing.T) {
	// Тест на сохранение порядка элементов из первого слайса
	slice1 := []string{"z", "a", "m", "b", "c"}
	slice2 := []string{"a", "c"}
	expected := []string{"z", "m", "b"}

	result := Difference(slice1, slice2)

	if !stringSlicesEqual(result, expected) {
		t.Errorf("Порядок не сохранен. Получено: %v, ожидалось: %v", result, expected)
	}
}

func TestDifference_Performance(t *testing.T) {
	// Тест производительности с большими слайсами
	slice1 := make([]string, 1000)
	slice2 := make([]string, 500)

	// Заполняем слайсы
	for i := 0; i < 1000; i++ {
		slice1[i] = fmt.Sprintf("item%d", i)
	}
	for i := 0; i < 500; i++ {
		slice2[i] = fmt.Sprintf("item%d", i*2) // Каждый второй элемент из первого слайса
	}

	result := Difference(slice1, slice2)

	// Должно остаться 500 элементов (каждый второй удален)
	if len(result) != 500 {
		t.Errorf("Ожидалось 500 элементов, получено %d", len(result))
	}
}

// Бенчмарк-тесты
func BenchmarkDifference_Small(b *testing.B) {
	slice1 := []string{"a", "b", "c", "d", "e", "f", "g", "h"}
	slice2 := []string{"b", "d", "f", "h"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Difference(slice1, slice2)
	}
}

func BenchmarkDifference_Medium(b *testing.B) {
	slice1 := make([]string, 1000)
	slice2 := make([]string, 500)

	for i := 0; i < 1000; i++ {
		slice1[i] = fmt.Sprintf("item%d", i)
	}
	for i := 0; i < 500; i++ {
		slice2[i] = fmt.Sprintf("item%d", i*2)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Difference(slice1, slice2)
	}
}

func BenchmarkDifference_Large(b *testing.B) {
	slice1 := make([]string, 10000)
	slice2 := make([]string, 5000)

	for i := 0; i < 10000; i++ {
		slice1[i] = fmt.Sprintf("item%d", i)
	}
	for i := 0; i < 5000; i++ {
		slice2[i] = fmt.Sprintf("item%d", i*2)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Difference(slice1, slice2)
	}
}

func BenchmarkDifference_VeryLarge(b *testing.B) {
	slice1 := make([]string, 100000)
	slice2 := make([]string, 50000)

	for i := 0; i < 100000; i++ {
		slice1[i] = fmt.Sprintf("item%d", i)
	}
	for i := 0; i < 50000; i++ {
		slice2[i] = fmt.Sprintf("item%d", i*2)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Difference(slice1, slice2)
	}
}
