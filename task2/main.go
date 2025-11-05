package main

import (
	"fmt"
	"math/rand"
)

func main() {
	// 1. Создайте СЛАЙС целых чисел originalSlice, содержащий 10 произвольных значений, которые генерируются случайным образом (при каждом запуске должны получаться новые значения)
	originalSlice := generateRandomSlice(10)
	fmt.Printf("1. Исходный слайс: %v\n", originalSlice)

	// 2. Напишите функцию sliceExample, которая принимает слайс и возвращает новый слайс, содержащий только четные числа из исходного слайса.
	evenSlice := sliceExample(originalSlice)
	fmt.Printf("2. Четные числа: %v\n", evenSlice)

	// 3. Напишите функцию addElements, которая принимает слайс и число. Функция должна добавлять это число в конец слайса и возвращать новый слайс.
	numberToAdd := 100
	extendedSlice := addElements(originalSlice, numberToAdd)
	fmt.Printf("3. После добавления %d: %v\n", numberToAdd, extendedSlice)

	// 4. Напишите функцию copySlice, которая принимает слайс и возвращает его копию. Убедитесь, что изменения в оригинальном слайсе не влияют на его копию.
	copiedSlice := copySlice(originalSlice)
	// Изменяем оригинал
	originalSlice[0] = 999
	fmt.Printf("4.1 Оригинал после изменения: %v\n", originalSlice)
	fmt.Printf("4.2 Копия не изменилась: %v\n", copiedSlice)

	// 5. Напишите функцию removeElement, которая принимает слайс и индекс элемента, который нужно удалить. Функция должна возвращать новый слайс без элемента по указанному индексу.
	indexToRemove := 0
	sliceWithoutElement := removeElement(originalSlice, indexToRemove)
	fmt.Printf("5. После удаления элемента с индексом %d: %v\n", indexToRemove, sliceWithoutElement)

	// 6. Напишите main функцию, в которой протестируете все вышеописанные функции. Выведите результаты на экран.
}

func generateRandomSlice(length int) []int {
	slice := make([]int, 0, length)

	for i := 0; i < length; i++ {
		slice = append(slice, rand.Intn(100))
	}
	return slice
}

func sliceExample(slice []int) []int {
	even := make([]int, 0, len(slice)/2)

	for i := 0; i < len(slice); i++ {
		if slice[i]%2 == 0 {
			even = append(even, slice[i])
		}
	}
	return even
}

func addElements(slice []int, num int) []int {
	newSlice := make([]int, len(slice), len(slice)+1)
	copy(newSlice, slice)
	newSlice = append(newSlice, num)
	return newSlice
}

func copySlice(slice []int) []int {
	newSlice := make([]int, len(slice))
	copy(newSlice, slice)
	return newSlice
}

func removeElement(slice []int, index int) []int {
	if index < 0 || index >= len(slice) {
		return slice
	}

	newSlice := make([]int, len(slice)-1)
	copy(newSlice, slice[:index])
	copy(newSlice[index:], slice[index+1:])
	return newSlice
}
