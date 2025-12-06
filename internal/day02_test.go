package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart2(t *testing.T) {
	result := Day2("../inputs/day02-sample.txt")

	assert.Equal(t, 4174379265, result)
}

func TestTwoDigit(t *testing.T) {
	result := SearchRangePart2(Range{low: 11, high: 22})
	assert.Equal(t, result, []int{11, 22})
}

func TestSixDigit(t *testing.T) {
	result := SearchRangePart2(Range{low: 565653, high: 565659})
	assert.Equal(t, result, []int{565656})
}
