package main

import (
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name     string
		size     int
		wantSize int
	}{
		{name: "нулевой размер", size: 0, wantSize: 0},
		{name: "отрицательный размер", size: -5, wantSize: 0},
		{name: "один элемент", size: 1, wantSize: 1},
		{name: "обычный размер", size: 1000, wantSize: 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)

			assert.Len(t, got, tt.wantSize)
			for _, value := range got {
				assert.GreaterOrEqual(t, value, 0)
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "nil слайс", data: nil, want: 0},
		{name: "пустой слайс", data: []int{}, want: 0},
		{name: "один элемент", data: []int{42}, want: 42},
		{name: "максимум в начале", data: []int{9, 1, 2, 3}, want: 9},
		{name: "максимум в конце", data: []int{1, 2, 3, 9}, want: 9},
		{name: "максимум в середине", data: []int{1, 9, 3}, want: 9},
		{name: "все элементы равны", data: []int{5, 5, 5}, want: 5},
		{name: "несколько одинаковых максимумов", data: []int{7, 3, 7}, want: 7},
		{name: "отрицательные числа", data: []int{-3, -1, -2}, want: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, maximum(tt.data))
		})
	}
}

func TestMaxChunks(t *testing.T) {
	// Размеры вокруг границ: меньше, равно и больше CHUNKS, кратные и некратные CHUNKS.
	sizes := []int{0, 1, 2, CHUNKS - 1, CHUNKS, CHUNKS + 1, 2*CHUNKS - 1, 2 * CHUNKS, 1000, 1003}

	for _, size := range sizes {
		// Максимум ставим в каждую позицию слайса: так проверяются все части,
		// включая остаток в конце слайса, который легко потерять при делении на части.
		for position := 0; position < size; position++ {
			data := make([]int, size)
			for i := range data {
				data[i] = 1
			}
			data[position] = 100

			assert.Equal(t, 100, maxChunks(data), "размер %d, максимум на позиции %d", size, position)
		}
	}

	t.Run("пустой слайс", func(t *testing.T) {
		assert.Zero(t, maxChunks([]int{}))
		assert.Zero(t, maxChunks(nil))
	})

	t.Run("совпадает с maximum на случайных данных", func(t *testing.T) {
		random := rand.New(rand.NewSource(1))
		for round := 0; round < 100; round++ {
			data := make([]int, random.Intn(5000))
			for i := range data {
				data[i] = random.Intn(1_000_000) + 1
			}

			assert.Equal(t, maximum(data), maxChunks(data), "размер %d", len(data))
		}
	})
}

func BenchmarkMaximum(b *testing.B) {
	data := generateRandomElements(SIZE)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		maximum(data)
	}
}

func BenchmarkMaxChunks(b *testing.B) {
	data := generateRandomElements(SIZE)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		maxChunks(data)
	}
}
