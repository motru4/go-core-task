package main

import (
	"context"
	"testing"
	"time"
)

// TestMergeChannels_Empty проверяет слияние пустого списка каналов
func TestMergeChannels_Empty(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	merged := MergeChannels(ctx)

	// Канал должен быть сразу закрыт
	select {
	case _, open := <-merged:
		if open {
			t.Error("Объединенный канал должен быть закрыт при отсутствии входных каналов")
		}
	default:
		t.Error("Объединенный канал должен быть закрыт при отсутствии входных каналов")
	}
}

// TestMergeChannels_SingleChannel проверяет слияние одного канала
func TestMergeChannels_SingleChannel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch := CreateChannel([]int{1, 2, 3})
	merged := MergeChannels(ctx, ch)

	expected := []int{1, 2, 3}
	var result []int

	for value := range merged {
		result = append(result, value)
	}

	if !equalSlices(result, expected) {
		t.Errorf("Ожидалось %v, получено %v", expected, result)
	}
}

// TestMergeChannels_MultipleChannels проверяет слияние нескольких каналов
func TestMergeChannels_MultipleChannels(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch1 := CreateChannel([]int{1, 2, 3})
	ch2 := CreateChannel([]int{4, 5, 6})
	ch3 := CreateChannel([]int{7, 8, 9})

	merged := MergeChannels(ctx, ch1, ch2, ch3)

	// Собираем все значения
	var result []int
	for value := range merged {
		result = append(result, value)
	}

	// Проверяем, что получили все 9 значений
	if len(result) != 9 {
		t.Errorf("Ожидалось 9 значений, получено %d", len(result))
	}

	// Проверяем, что все значения от 1 до 9 присутствуют
	expectedValues := map[int]bool{
		1: true, 2: true, 3: true,
		4: true, 5: true, 6: true,
		7: true, 8: true, 9: true,
	}
	for _, v := range result {
		if !expectedValues[v] {
			t.Errorf("Неожиданное значение: %d", v)
		}
		delete(expectedValues, v)
	}

	if len(expectedValues) != 0 {
		t.Errorf("Не все ожидаемые значения получены: %v", expectedValues)
	}
}

// TestMergeChannels_ContextCancellation проверяет отмену через контекст
func TestMergeChannels_ContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	// Создаем канал, который будет отправлять значения
	ch := make(chan int)
	go func() {
		defer close(ch)
		for i := 0; i < 100; i++ {
			ch <- i
		}
	}()

	merged := MergeChannels(ctx, ch)

	// Читаем несколько значений
	for i := 0; i < 5; i++ {
		value := <-merged
		if value != i {
			t.Errorf("Ожидалось %d, получено %d", i, value)
		}
	}

	// Отменяем контекст
	cancel()

	// Даем время на обработку отмены
	time.Sleep(10 * time.Millisecond)

	// Пытаемся прочитать из канала - он должен быть закрыт или скоро закроется
	timeout := time.After(100 * time.Millisecond)
	readMore := true
	for readMore {
		select {
		case _, open := <-merged:
			if !open {
				readMore = false
			}
		case <-timeout:
			readMore = false
			// Таймаут - это нормально, главное что нет deadlock
		}
	}
}

// TestMergeChannels_ContextTimeout проверяет завершение по таймауту контекста
func TestMergeChannels_ContextTimeout(t *testing.T) {
	// Создаем контекст с очень маленьким таймаутом
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
	defer cancel()

	// Создаем канал с задержкой, которая больше таймаута
	ch := CreateChannelWithDelay([]int{1, 2, 3, 4, 5}, 10*time.Millisecond)

	merged := MergeChannels(ctx, ch)

	// Считаем, сколько значений успеем получить
	count := 0
	for range merged {
		count++
	}

	// Должны получить 0 значений из-за таймаута
	if count != 0 {
		t.Errorf("При таймауте 1ms не должно быть получено значений, но получено %d", count)
	}
}

// TestMergeChannels_DifferentLengths проверяет слияние каналов разной длины
func TestMergeChannels_DifferentLengths(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch1 := CreateChannel([]int{1, 2})          // 2 значения
	ch2 := CreateChannel([]int{3, 4, 5, 6, 7}) // 5 значений
	ch3 := CreateChannel([]int{8})             // 1 значение

	merged := MergeChannels(ctx, ch1, ch2, ch3)

	var result []int
	for value := range merged {
		result = append(result, value)
	}

	if len(result) != 8 {
		t.Errorf("Ожидалось 8 значений, получено %d", len(result))
	}
}

// TestMergeChannels_EmptyChannels проверяет слияние пустых каналов
func TestMergeChannels_EmptyChannels(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch1 := CreateChannel([]int{})
	ch2 := CreateChannel([]int{})
	ch3 := CreateChannel([]int{})

	merged := MergeChannels(ctx, ch1, ch2, ch3)

	// Должен быть закрыт сразу, так как все входные каналы пусты
	select {
	case _, open := <-merged:
		if open {
			t.Error("Объединенный канал должен быть закрыт при пустых входных каналах")
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Объединенный канал должен быть закрыт немедленно")
	}
}

// TestMergeChannels_ConcurrentSafety проверяет безопасность при конкурентном доступе
func TestMergeChannels_ConcurrentSafety(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Создаем несколько каналов
	channels := make([]<-chan int, 10)
	for i := 0; i < 10; i++ {
		channels[i] = CreateChannel([]int{i * 10, i*10 + 1, i*10 + 2})
	}

	merged := MergeChannels(ctx, channels...)

	// Читаем все значения
	var result []int
	for value := range merged {
		result = append(result, value)
	}

	// Должно быть 30 значений (10 каналов × 3 значения)
	if len(result) != 30 {
		t.Errorf("Ожидалось 30 значений, получено %d", len(result))
	}
}

// TestMergeChannels_Order проверяет, что порядок не гарантирован
func TestMergeChannels_Order(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Создаем каналы, которые отправляют значения с разной задержкой
	slowCh := make(chan int)
	fastCh := make(chan int)

	go func() {
		defer close(slowCh)
		time.Sleep(10 * time.Millisecond)
		slowCh <- 1
	}()

	go func() {
		defer close(fastCh)
		fastCh <- 2
	}()

	merged := MergeChannels(ctx, slowCh, fastCh)

	// Первым может прийти любое значение
	firstValue := <-merged
	secondValue := <-merged

	// Проверяем, что оба значения получены
	if firstValue != 1 && firstValue != 2 {
		t.Errorf("Неожиданное первое значение: %d", firstValue)
	}
	if secondValue != 1 && secondValue != 2 {
		t.Errorf("Неожиданное второе значение: %d", secondValue)
	}
	if firstValue == secondValue {
		t.Errorf("Значения не должны совпадать: %d, %d", firstValue, secondValue)
	}
}

// TestMergeChannels_ClosedChannels проверяет работу с уже закрытыми каналами
func TestMergeChannels_ClosedChannels(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch1 := make(chan int)
	close(ch1)

	ch2 := make(chan int)
	close(ch2)

	merged := MergeChannels(ctx, ch1, ch2)

	// Канал должен быть закрыт
	select {
	case _, open := <-merged:
		if open {
			t.Error("Объединенный канал должен быть закрыт при закрытых входных каналах")
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Таймаут при ожидании закрытия канала")
	}
}

// TestMergeChannels_AlreadyCancelledContext проверяет работу с уже отмененным контекстом
func TestMergeChannels_AlreadyCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Немедленно отменяем

	ch := CreateChannel([]int{1, 2, 3})
	merged := MergeChannels(ctx, ch)

	// Канал должен быть закрыт сразу
	select {
	case _, open := <-merged:
		if open {
			t.Error("Объединенный канал должен быть закрыт при отмененном контексте")
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Таймаут при ожидании закрытия канала")
	}
}

// TestMergeChannels_ManyChannels проверяет работу с большим количеством каналов
func TestMergeChannels_ManyChannels(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Создаем 100 каналов
	channels := make([]<-chan int, 100)
	for i := 0; i < 100; i++ {
		channels[i] = CreateChannel([]int{i})
	}

	merged := MergeChannels(ctx, channels...)

	// Должны получить 100 значений
	count := 0
	for range merged {
		count++
	}

	if count != 100 {
		t.Errorf("Ожидалось 100 значений, получено %d", count)
	}
}

// Вспомогательная функция для сравнения слайсов
func equalSlices(a, b []int) bool {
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

// Бенчмарк-тесты

// BenchmarkMergeChannels измеряет производительность слияния каналов
func BenchmarkMergeChannels(b *testing.B) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i := 0; i < b.N; i++ {
		ch1 := CreateChannel([]int{1, 2, 3})
		ch2 := CreateChannel([]int{4, 5, 6})
		ch3 := CreateChannel([]int{7, 8, 9})

		merged := MergeChannels(ctx, ch1, ch2, ch3)

		for range merged {
		}
	}
}

// BenchmarkMergeChannels_ManyChannels измеряет производительность при большом количестве каналов
func BenchmarkMergeChannels_ManyChannels(b *testing.B) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i := 0; i < b.N; i++ {
		channels := make([]<-chan int, 100)
		for j := 0; j < 100; j++ {
			channels[j] = CreateChannel([]int{j, j + 1, j + 2})
		}

		merged := MergeChannels(ctx, channels...)

		for range merged {
		}
	}
}

// BenchmarkMergeChannels_HighVolume измеряет производительность при большом объеме данных
func BenchmarkMergeChannels_HighVolume(b *testing.B) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i := 0; i < b.N; i++ {
		ch1 := make(chan int)
		ch2 := make(chan int)

		go func() {
			defer close(ch1)
			for j := 0; j < 1000; j++ {
				ch1 <- j
			}
		}()

		go func() {
			defer close(ch2)
			for j := 0; j < 1000; j++ {
				ch2 <- j + 1000
			}
		}()

		merged := MergeChannels(ctx, ch1, ch2)

		for range merged {
		}
	}
}
