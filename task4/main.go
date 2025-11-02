package main

// На вход подаются два неупорядоченных слайса строк.
// Например:
// slice1 := []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"}
// slice2 := []string{"banana", "date", "fig"}
// Напишите функцию, которая возвращает слайс строк, содержащий элементы, которые есть в первом слайсе, но отсутствуют во втором.
import (
	"fmt"
)

func Difference(slice1, slice2 []string) []string {
	set := make(map[string]bool)
	for _, item := range slice2 {
		set[item] = true
	}

	result := make([]string, 0)
	for _, item := range slice1 {
		if !set[item] {
			result = append(result, item)
		}
	}

	return result
}

func main() {
	// Пример из задания
	slice1 := []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"}
	slice2 := []string{"banana", "date", "fig"}

	result := Difference(slice1, slice2)
	fmt.Printf("slice1: %v\n", slice1)
	fmt.Printf("slice2: %v\n", slice2)
	fmt.Printf("Разность (slice1 - slice2): %v\n", result)

	// Пример 2: Все элементы совпадают
	same1 := []string{"a", "b", "c"}
	same2 := []string{"a", "b", "c"}
	fmt.Printf("Все совпадают: %v\n", Difference(same1, same2))

	// Пример 3: Ничего не совпадает
	diff1 := []string{"x", "y", "z"}
	diff2 := []string{"a", "b", "c"}
	fmt.Printf("Ничего не совпадает: %v\n", Difference(diff1, diff2))
}
