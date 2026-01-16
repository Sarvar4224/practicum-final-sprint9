package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Пишите тесты в этом файле

func TestGenerateRandomElements(t *testing.T) {
	require.Equal(t, []int{}, generateRandomElements(0))
	require.Equal(t, []int{}, generateRandomElements(-999))
	require.Len(t, generateRandomElements(5), 5)
}

func TestMax(t *testing.T) {

	require.Equal(t, 0, maximum([]int{}))
	require.Equal(t, 0, maximum([]int{0}))
	require.Equal(t, 324, maximum([]int{321, 321, 324, -212, 0}))
	require.Equal(t, -212, maximum([]int{-213, -212}))
}
