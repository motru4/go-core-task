package main

import (
	"testing"
)

func TestStringIntMap_Add(t *testing.T) {
	m := NewStringIntMap()

	// Test 1: Добавление нового элемента
	m.Add("key1", 100)
	if !m.Exists("key1") {
		t.Error("Элемент не был добавлен")
	}

	// Test 2: Получение значения добавленного элемента
	value, exists := m.Get("key1")
	if !exists {
		t.Error("Не удалось получить добавленный элемент")
	}
	if value != 100 {
		t.Errorf("Ожидалось значение 100, получено %d", value)
	}

	// Test 3: Обновление существующего элемента
	m.Add("key1", 200)
	value, _ = m.Get("key1")
	if value != 200 {
		t.Errorf("Элемент не был обновлен. Ожидалось 200, получено %d", value)
	}

	// Test 4: Добавление нескольких элементов
	m.Add("key2", 300)
	m.Add("key3", 400)
	if len(m.items) != 3 {
		t.Errorf("Ожидалось 3 элемента, получено %d", len(m.items))
	}
}

func TestStringIntMap_Remove(t *testing.T) {
	m := NewStringIntMap()
	m.Add("remove_me", 999)
	m.Add("keep_me", 888)

	// Test 1: Удаление существующего элемента
	m.Remove("remove_me")
	if m.Exists("remove_me") {
		t.Error("Элемент не был удален")
	}

	// Test 2: Проверка что другие элементы остались
	if !m.Exists("keep_me") {
		t.Error("Неудаляемый элемент был удален")
	}

	// Test 3: Удаление несуществующего элемента (не должно паниковать)
	m.Remove("nonexistent_key")
	// Если не паникует - тест пройден

	// Test 4: Проверка размера после удаления
	if len(m.items) != 1 {
		t.Errorf("Ожидался 1 элемент после удаления, получено %d", len(m.items))
	}
}

func TestStringIntMap_Copy(t *testing.T) {
	m := NewStringIntMap()
	m.Add("original_key1", 111)
	m.Add("original_key2", 222)

	// Test 1: Создание копии
	copy := m.Copy()
	if copy == nil {
		t.Error("Copy() вернул nil")
	}

	// Test 2: Проверка содержимого копии
	if len(copy) != len(m.items) {
		t.Errorf("Размер копии (%d) не совпадает с оригиналом (%d)", len(copy), len(m.items))
	}

	// Test 3: Проверка значений в копии
	for key, originalValue := range m.items {
		copyValue, exists := copy[key]
		if !exists {
			t.Errorf("Ключ '%s' отсутствует в копии", key)
		}
		if copyValue != originalValue {
			t.Errorf("Значение для ключа '%s' в копии (%d) не совпадает с оригиналом (%d)",
				key, copyValue, originalValue)
		}
	}

	// Test 4: Независимость копии (изменение оригинала не должно влиять на копию)
	m.Add("new_key", 333)
	if _, exists := copy["new_key"]; exists {
		t.Error("Копия изменилась при изменении оригинала")
	}

	// Test 5: Изменение копии не должно влиять на оригинал
	copy["modified_key"] = 444
	if m.Exists("modified_key") {
		t.Error("Оригинал изменился при изменении копии")
	}
}

func TestStringIntMap_Exists(t *testing.T) {
	m := NewStringIntMap()
	m.Add("present_key", 123)

	tests := []struct {
		name     string
		key      string
		expected bool
	}{
		{"Существующий ключ", "present_key", true},
		{"Несуществующий ключ", "absent_key", false},
		{"Пустая строка", "", false},
		{"Ключ с пробелами", "  ", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := m.Exists(tt.key)
			if result != tt.expected {
				t.Errorf("Exists('%s') = %t, ожидалось %t", tt.key, result, tt.expected)
			}
		})
	}
}

func TestStringIntMap_Get(t *testing.T) {
	m := NewStringIntMap()
	m.Add("found_key", 999)

	// Test 1: Получение существующего элемента
	value, exists := m.Get("found_key")
	if !exists {
		t.Error("Get() не нашел существующий ключ")
	}
	if value != 999 {
		t.Errorf("Get() вернул %d, ожидалось 999", value)
	}

	// Test 2: Получение несуществующего элемента
	value, exists = m.Get("not_found_key")
	if exists {
		t.Error("Get() сообщил о наличии несуществующего ключа")
	}
	if value != 0 {
		t.Errorf("Get() для несуществующего ключа вернул %d, ожидалось 0", value)
	}

	// Test 3: Получение элемента с нулевым значением
	m.Add("zero_value_key", 0)
	value, exists = m.Get("zero_value_key")
	if !exists {
		t.Error("Get() не нашел ключ с нулевым значением")
	}
	if value != 0 {
		t.Errorf("Get() для ключа с нулевым значением вернул %d, ожидалось 0", value)
	}
}

func TestStringIntMap_Integration(t *testing.T) {
	// Комплексный интеграционный тест
	m := NewStringIntMap()

	// Добавляем элементы
	keys := []string{"a", "b", "c", "d"}
	values := []int{1, 2, 3, 4}

	for i, key := range keys {
		m.Add(key, values[i])
	}

	// Проверяем добавление
	if len(m.items) != len(keys) {
		t.Errorf("Ожидалось %d элементов, получено %d", len(keys), len(m.items))
	}

	// Проверяем значения
	for i, key := range keys {
		value, exists := m.Get(key)
		if !exists {
			t.Errorf("Ключ '%s' не найден после добавления", key)
		}
		if value != values[i] {
			t.Errorf("Для ключа '%s' ожидалось значение %d, получено %d", key, values[i], value)
		}
	}

	// Создаем копию
	copy := m.Copy()

	// Удаляем элемент из оригинала
	m.Remove("b")

	// Проверяем удаление
	if m.Exists("b") {
		t.Error("Элемент 'b' не был удален из оригинала")
	}
	if len(m.items) != len(keys)-1 {
		t.Errorf("После удаления ожидалось %d элементов, получено %d", len(keys)-1, len(m.items))
	}

	// Проверяем что копия не изменилась
	if len(copy) != len(keys) {
		t.Errorf("Размер копии изменился после удаления из оригинала")
	}
	if !m.Exists("a") || !m.Exists("c") || !m.Exists("d") {
		t.Error("Другие элементы были затронуты при удалении")
	}

	// Очищаем (косвенно) путем удаления всех элементов
	for _, key := range keys {
		m.Remove(key)
	}

	// Проверяем что карта пуста
	if len(m.items) != 0 {
		t.Errorf("После удаления всех элементов карта не пуста, размер: %d", len(m.items))
	}
}

func TestStringIntMap_EdgeCases(t *testing.T) {
	m := NewStringIntMap()

	// Test 1: Добавление с пустым ключом
	m.Add("", 999)
	value, exists := m.Get("")
	if !exists {
		t.Error("Пустой ключ не был добавлен")
	}
	if value != 999 {
		t.Errorf("Для пустого ключа ожидалось 999, получено %d", value)
	}

	// Test 2: Добавление с отрицательным значением
	m.Add("negative", -100)
	value, exists = m.Get("negative")
	if !exists || value != -100 {
		t.Errorf("Отрицательное значение не сохранилось корректно")
	}

	// Test 3: Добавление с нулевым значением
	m.Add("zero", 0)
	value, exists = m.Get("zero")
	if !exists || value != 0 {
		t.Errorf("Нулевое значение не сохранилось корректно")
	}

	// Test 4: Очень длинный ключ
	longKey := "very_long_key_"
	for i := 0; i < 100; i++ {
		longKey += "x"
	}
	m.Add(longKey, 123)
	value, exists = m.Get(longKey)
	if !exists || value != 123 {
		t.Errorf("Длинный ключ не обрабатывается корректно")
	}
}

// Бенчмарк-тесты для измерения производительности
func BenchmarkStringIntMap_Add(b *testing.B) {
	m := NewStringIntMap()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		m.Add("key", i)
	}
}

func BenchmarkStringIntMap_Get(b *testing.B) {
	m := NewStringIntMap()
	m.Add("key", 42)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		m.Get("key")
	}
}

func BenchmarkStringIntMap_Exists(b *testing.B) {
	m := NewStringIntMap()
	m.Add("key", 42)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		m.Exists("key")
	}
}

func BenchmarkStringIntMap_Remove(b *testing.B) {
	m := NewStringIntMap()
	// Предварительно заполняем данными для бенчмарка удаления
	for i := 0; i < 1000; i++ {
		m.Add(string(rune(i)), i)
	}
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		// Удаляем и сразу добавляем обратно для повторного использования
		m.Remove("A")
		m.Add("A", i)
	}
}

func BenchmarkStringIntMap_Copy(b *testing.B) {
	m := NewStringIntMap()
	// Заполняем карту для теста копирования
	for i := 0; i < 1000; i++ {
		m.Add(string(rune(i)), i)
	}
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		m.Copy()
	}
}
