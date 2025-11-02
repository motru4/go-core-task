package main

import "fmt"

// #### Задание 5
// На вход подаются два неупорядоченных слайса int любой длины.
// Например:
// a := []int{65, 3, 58, 678, 64}
// b := []int{64, 2, 3, 43}
// Напишите функцию, которая проверяет, есть ли пересечения значений между двумя слайсами и возвращает:
// - bool значение есть ли хотя бы одно пересечение в значениях входных срезов
// - срез []int с пересеченными значениями (если таких значений нет, то возвращать пустой срез).
// Т. е. если взать слайсы a и b из премере, то вернет ```true, []int{64, 3}```.

func Intersection(a, b []int) (bool, []int) {
	set := make(map[int]bool)
	for _, num := range a {
		set[num] = true
	}

	result := make([]int, 0)
	for _, num := range b {
		if set[num] {
			result = append(result, num)
			// Удаляем из set, чтобы избежать дубликатов в результате
			delete(set, num)
		}
	}

	hasIntersection := len(result) > 0
	return hasIntersection, result
}

func main() {
	a := []int{65, 3, 58, 678, 64}
	b := []int{64, 2, 3, 43}

	hasIntersection, common := Intersection(a, b)

	fmt.Printf("Слайс a: %v\n", a)
	fmt.Printf("Слайс b: %v\n", b)
	fmt.Printf("Есть пересечение: %t\n", hasIntersection)
	fmt.Printf("Пересекающиеся элементы: %v\n", common)
}
