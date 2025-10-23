package main

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"strings"
)

func main() {
	// 1. Создает несколько переменных различных типов данных
	var numDecimal int = 42
	var numOctal int = 052
	var numHexadecimal int = 0x2A
	var pi float64 = 3.14
	var name string = "Golang"
	var isActive bool = true
	var complexNum complex64 = 1 + 2i

	variables := []interface{}{numDecimal, numOctal, numHexadecimal, pi, name, isActive, complexNum}

	// 2. Определяет тип каждой переменной и выводит его на экран
	fmt.Println("Типы переменных:")
	types := getTypes(variables...)
	for i, v := range variables {
		fmt.Printf("Переменная %d: %v -> %s\n", i+1, v, types[i])
	}
	fmt.Println()

	// 3. Преобразует все переменные в строковый тип и объединяет их в одну строку
	fmt.Println("Преобразование в строки:")
	strs := convertToStrings(variables...)
	for i, s := range strs {
		fmt.Printf("Переменная %d как строка: %s\n", i+1, s)
	}

	combined := combineStrings(strs)
	fmt.Printf("\nОбъединенная строка: %s\n\n", combined)
	fmt.Printf("Длина строки: %d\n\n", len(combined))

	// 4. Преобразовать эту строку в срез рун.
	runes := stringToRunes(combined)
	fmt.Printf("Срез рун: %v\n", runes)
	fmt.Printf("Длина среза рун: %d\n\n", len(runes))

	// 5. Захэшировать этот срез рун SHA256, добавив в середину соль "go-2024" и вывести результат
	saltedRunes := insertSalt(runes, "go-2024")
	hash := hashRunes(saltedRunes)

	fmt.Printf("Срез рун после добавления соли: %v\n", saltedRunes)
	fmt.Printf("Длина среза рун после добавления соли: %d\n\n", len(saltedRunes))
	fmt.Printf("SHA256 хэш: %s\n", hash)
}

func getTypes(variables ...interface{}) []string {
	types := make([]string, len(variables))
	for i, v := range variables {
		types[i] = reflect.TypeOf(v).String()
	}
	return types
}

func convertToStrings(variables ...interface{}) []string {
	strs := make([]string, len(variables))
	for i, v := range variables {
		switch val := v.(type) {
		case int:
			strs[i] = fmt.Sprintf("%d", val)
		case float64:
			strs[i] = fmt.Sprintf("%.2f", val)
		case string:
			strs[i] = val
		case bool:
			strs[i] = fmt.Sprintf("%t", val)
		case complex64:
			strs[i] = fmt.Sprintf("%.1f", val)
		default:
			strs[i] = fmt.Sprintf("%v", val)
		}
	}
	return strs
}

func combineStrings(strs []string) string {
	return strings.Join(strs, "")
}

func stringToRunes(s string) []rune {
	return []rune(s)
}

func insertSalt(runes []rune, salt string) []rune {
	saltRunes := []rune(salt)
	mid := len(runes) / 2

	result := make([]rune, len(runes)+len(saltRunes))
	copy(result, runes[:mid])
	copy(result[mid:], saltRunes)
	copy(result[mid+len(saltRunes):], runes[mid:])

	return result
}

func hashRunes(runes []rune) string {
	str := string(runes)
	hash := sha256.Sum256([]byte(str))
	return fmt.Sprintf("%x", hash)
}
