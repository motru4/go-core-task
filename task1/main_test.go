package main

import (
	"crypto/sha256"
	"fmt"
	"testing"
)

func TestGetTypes(t *testing.T) {
	var numDecimal int = 42
	var pi float64 = 3.14
	var name string = "Golang"
	var isActive bool = true

	variables := []interface{}{numDecimal, pi, name, isActive}
	types := getTypes(variables...)

	expected := []string{"int", "float64", "string", "bool"}
	for i, exp := range expected {
		if types[i] != exp {
			t.Errorf("Ожидался тип %s, но получен %s", exp, types[i])
		}
	}
}

func TestConvertToStrings(t *testing.T) {
	var numDecimal int = 42
	var pi float64 = 3.14
	var name string = "Golang"
	var isActive bool = true

	variables := []interface{}{numDecimal, pi, name, isActive}
	strs := convertToStrings(variables...)

	expected := []string{"42", "3.14", "Golang", "true"}
	for i, exp := range expected {
		if strs[i] != exp {
			t.Errorf("Ожидалась строка %s, но получена %s", exp, strs[i])
		}
	}
}

func TestCombineStrings(t *testing.T) {
	strs := []string{"Hello", "World", "Go"}
	result := combineStrings(strs)
	expected := "HelloWorldGo"

	if result != expected {
		t.Errorf("Ожидалась строка %s, но получена %s", expected, result)
	}
}

func TestStringToRunes(t *testing.T) {
	input := "Hello"
	result := stringToRunes(input)
	expected := []rune{'H', 'e', 'l', 'l', 'o'}

	if len(result) != len(expected) {
		t.Errorf("Ожидалась длина %d, но получена %d", len(expected), len(result))
	}

	for i, r := range expected {
		if result[i] != r {
			t.Errorf("На позиции %d: ожидалась руна %c, но получена %c", i, r, result[i])
		}
	}
}

func TestInsertSalt(t *testing.T) {
	runes := []rune("HelloWorld")
	salt := "123"
	result := insertSalt(runes, salt)

	expected := []rune("Hello123World")

	if len(result) != len(expected) {
		t.Errorf("Ожидалась длина %d, но получена %d", len(expected), len(result))
	}

	for i, r := range expected {
		if result[i] != r {
			t.Errorf("На позиции %d: ожидалась руна %c, но получена %c", i, r, result[i])
		}
	}
}

func TestHashRunes(t *testing.T) {
	runes := []rune("test string")
	result := hashRunes(runes)

	// Проверяем, что хэш имеет правильную длину (64 символа для SHA256)
	if len(result) != 64 {
		t.Errorf("Ожидалась длина хэша 64, но получена %d", len(result))
	}

	// Проверяем, что хэш вычисляется детерминистично
	expectedHash := sha256.Sum256([]byte("test string"))
	expected := fmt.Sprintf("%x", expectedHash)

	if result != expected {
		t.Errorf("Ожидался хэш %s, но получен %s", expected, result)
	}
}
