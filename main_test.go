package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Пишите тесты в этом файле
func TestGenerateRandomElements(t *testing.T) {

	// 0 элементов
	zero := generateRandomElements(0)
	assert.Equal(t, 0, len(zero))

	// 5 элементов
	fine := generateRandomElements(5)
	assert.Equal(t, 5, len(fine))

}

func TestMaximum(t *testing.T) {

	// пустой срез
	assert.Equal(t, 0, maximum([]int{}))

	// один элемент
	assert.Equal(t, 10, maximum([]int{10}))

	// все элементы одинаковы
	assert.Equal(t, 5, maximum([]int{5, 5, 5}))

	// максимум - первый элемент
	assert.Equal(t, 57, maximum([]int{57, 4, 3}))

	// максимум - средний элемент
	assert.Equal(t, 63, maximum([]int{7, 63, 20}))

	// максимум - последний элемент
	assert.Equal(t, 99, maximum([]int{53, 5, 99}))

	// много элементов
	assert.Equal(t, 105, maximum([]int{13, 5, 105, 3, 93, 45, 2, 52}))
}
