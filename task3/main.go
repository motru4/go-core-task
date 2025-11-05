package main

import "fmt"

// Реализуйте структуру данных StringIntMap, которая будет использоваться для хранения пар "строка - целое число".
type StringIntMap struct {
	items map[string]int
}

func NewStringIntMap() *StringIntMap {
	return &StringIntMap{
		items: make(map[string]int),
	}
}

func (m *StringIntMap) Add(key string, value int) {
	m.items[key] = value
}

func (m *StringIntMap) Remove(key string) {
	delete(m.items, key)
}

func (m *StringIntMap) Copy() map[string]int {
	copy := make(map[string]int, len(m.items))

	for key, value := range m.items {
		copy[key] = value
	}

	return copy
}

func (m *StringIntMap) Exists(key string) bool {
	_, ok := m.items[key]
	return ok
}

func (m *StringIntMap) Get(key string) (int, bool) {
	value, ok := m.items[key]
	return value, ok
}

func (m *StringIntMap) String() string {
	return fmt.Sprintf("%v", m.items)
}

func main() {
	// Создаем новую карту
	myMap := NewStringIntMap()

	// 1. Добавление элемента: Метод Add(key string, value int), который добавляет новую пару "ключ-значение" в карту.
	fmt.Println("\n1. Добавление элементов:")
	myMap.Add("apple", 10)
	myMap.Add("banana", 20)
	myMap.Add("orange", 30)
	myMap.Add("strawberry", 40)
	myMap.Add("grape", 50)
	myMap.Add("pineapple", 52)
	fmt.Printf("Карта после добавления: %v\n", myMap)

	// 2. Удаление элемента: Метод Remove(key string), который удаляет элемент по ключу из карты.
	fmt.Println("\n2. Удаление элемента:")
	myMap.Remove("strawberry")
	fmt.Printf("Карта после удаления 'strawberry': %v\n", myMap)

	// 3. Копирование карты: Метод Copy() map[string]int, который возвращает новую карту, содержащую все элементы текущей карты.
	fmt.Println("\n3. Копирование карты:")
	copiedMap := myMap.Copy()
	fmt.Printf("Оригинальная карта: %v\n", myMap)
	fmt.Printf("Скопированная карта: %v\n", copiedMap)

	// 4. Проверка наличия ключа: Метод Exists(key string) bool, который проверяет, существует ли ключ в карте.
	fmt.Println("\n4. Проверка наличия ключа:")
	fmt.Printf("Ключ 'apple' существует: %t\n", myMap.Exists("apple"))
	fmt.Printf("Ключ 'grape' существует: %t\n", myMap.Exists("grape"))
	fmt.Printf("Ключ 'strawberry' существует: %t\n", myMap.Exists("strawberry"))

	// 5. Получение значения: Метод Get(key string) (int, bool), который возвращает значение по ключу и булевый флаг, указывающий на успешность операции.
	fmt.Println("\n5. Получение значения:")
	if value, exists := myMap.Get("pineapple"); !exists {
		fmt.Println("Ключ 'pineapple' не найден")
	} else {
		fmt.Printf("Значение для 'pineapple': %d\n", value)
	}
}
