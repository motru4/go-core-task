package main

import (
	"testing"
)

func intSlicesEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}

	countA := make(map[int]int)
	countB := make(map[int]int)

	for _, num := range a {
		countA[num]++
	}
	for _, num := range b {
		countB[num]++
	}

	for num, count := range countA {
		if countB[num] != count {
			return false
		}
	}
	for num, count := range countB {
		if countA[num] != count {
			return false
		}
	}

	return true
}

func TestIntersection(t *testing.T) {
	tests := []struct {
		name          string
		a             []int
		b             []int
		expectedBool  bool
		expectedSlice []int
	}{
		{
			name:          "Пример из задания",
			a:             []int{65, 3, 58, 678, 64},
			b:             []int{64, 2, 3, 43},
			expectedBool:  true,
			expectedSlice: []int{64, 3},
		},
		{
			name:          "Нет пересечений",
			a:             []int{1, 2, 3},
			b:             []int{4, 5, 6},
			expectedBool:  false,
			expectedSlice: []int{},
		},
		{
			name:          "Полное пересечение",
			a:             []int{10, 20, 30},
			b:             []int{10, 20, 30},
			expectedBool:  true,
			expectedSlice: []int{10, 20, 30},
		},
		{
			name:          "Частичное пересечение",
			a:             []int{1, 2, 3, 4, 5},
			b:             []int{3, 4, 5, 6, 7},
			expectedBool:  true,
			expectedSlice: []int{3, 4, 5},
		},
		{
			name:          "Оба слайса пустые",
			a:             []int{},
			b:             []int{},
			expectedBool:  false,
			expectedSlice: []int{},
		},
		{
			name:          "Первый слайс пустой",
			a:             []int{},
			b:             []int{1, 2, 3},
			expectedBool:  false,
			expectedSlice: []int{},
		},
		{
			name:          "Второй слайс пустой",
			a:             []int{1, 2, 3},
			b:             []int{},
			expectedBool:  false,
			expectedSlice: []int{},
		},
		{
			name:          "Дубликаты в обоих слайсах",
			a:             []int{1, 2, 2, 3, 3, 3},
			b:             []int{2, 2, 3, 2, 4},
			expectedBool:  true,
			expectedSlice: []int{2, 3}, // Дубликаты удаляются
		},
		{
			name:          "Отрицательные числа",
			a:             []int{-1, -2, -3, 0, 1},
			b:             []int{-2, 0, 2},
			expectedBool:  true,
			expectedSlice: []int{-2, 0},
		},
		{
			name:          "Большие числа",
			a:             []int{1000000, 2000000, 3000000},
			b:             []int{2000000, 4000000},
			expectedBool:  true,
			expectedSlice: []int{2000000},
		},
		{
			name:          "Один общий элемент",
			a:             []int{1, 2, 3, 4, 5},
			b:             []int{5, 6, 7, 8},
			expectedBool:  true,
			expectedSlice: []int{5},
		},
		{
			name:          "Все элементы второго в первом",
			a:             []int{1, 2, 3, 4, 5, 6},
			b:             []int{2, 4, 6},
			expectedBool:  true,
			expectedSlice: []int{2, 4, 6},
		},
		{
			name:          "Все элементы первого во втором",
			a:             []int{10, 20},
			b:             []int{5, 10, 15, 20, 25},
			expectedBool:  true,
			expectedSlice: []int{10, 20},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasIntersection, result := Intersection(tt.a, tt.b)

			if hasIntersection != tt.expectedBool {
				t.Errorf("Intersection(%v, %v) bool = %t, ожидалось %t",
					tt.a, tt.b, hasIntersection, tt.expectedBool)
			}

			if !intSlicesEqual(result, tt.expectedSlice) {
				t.Errorf("Intersection(%v, %v) slice = %v, ожидалось %v",
					tt.a, tt.b, result, tt.expectedSlice)
			}
		})
	}
}

func TestIntersection_Unordered(t *testing.T) {
	// Тест на то, что порядок не важен в результате
	a := []int{3, 1, 2}
	b := []int{2, 3, 4}

	_, result := Intersection(a, b)

	// Результат должен содержать 2 и 3, но порядок может быть любой
	expected1 := []int{2, 3}
	expected2 := []int{3, 2}

	if !intSlicesEqual(result, expected1) && !intSlicesEqual(result, expected2) {
		t.Errorf("Intersection(%v, %v) = %v, ожидалось %v или %v",
			a, b, result, expected1, expected2)
	}
}

func TestIntersection_Performance(t *testing.T) {
	// Тест производительности с большими слайсами
	a := make([]int, 10000)
	b := make([]int, 10000)

	// Заполняем слайсы с частичным пересечением
	for i := 0; i < 10000; i++ {
		a[i] = i
		b[i] = i + 5000 // Пересечение с 5000 до 9999
	}

	hasIntersection, result := Intersection(a, b)

	if !hasIntersection {
		t.Error("Ожидалось пересечение для больших слайсов")
	}

	if len(result) != 5000 {
		t.Errorf("Ожидалось 5000 общих элементов, получено %d", len(result))
	}
}

// Бенчмарк-тесты
func BenchmarkIntersection_Small(b *testing.B) {
	a := []int{1, 2, 3, 4, 5, 6, 7, 8}
	b1 := []int{5, 6, 7, 8, 9, 10}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Intersection(a, b1)
	}
}

func BenchmarkIntersection_Medium(b *testing.B) {
	a := make([]int, 1000)
	b1 := make([]int, 1000)

	for i := 0; i < 1000; i++ {
		a[i] = i
		b1[i] = i + 500 // 500 общих элементов
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Intersection(a, b1)
	}
}

func BenchmarkIntersection_Large(b *testing.B) {
	a := make([]int, 10000)
	b1 := make([]int, 10000)

	for i := 0; i < 10000; i++ {
		a[i] = i
		b1[i] = i + 5000 // 5000 общих элементов
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Intersection(a, b1)
	}
}

func BenchmarkIntersection_VeryLarge(b *testing.B) {
	a := make([]int, 100000)
	b1 := make([]int, 100000)

	for i := 0; i < 100000; i++ {
		a[i] = i
		b1[i] = i + 50000 // 50000 общих элементов
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Intersection(a, b1)
	}
}
