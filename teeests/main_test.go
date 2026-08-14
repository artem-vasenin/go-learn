package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHypo(t *testing.T) {
	table := []struct {
		a, b, want int
	}{
		{2, 2, 8},
		{1, 1, 2},
		{3, 3, 18},
		{0, 0, 0},
		{0, 1, 1},
	}
	for _, v := range table {
		is := Hypotenuse(v.a, v.b)
		assert.Equal(t, v.want, is)
	}
}
