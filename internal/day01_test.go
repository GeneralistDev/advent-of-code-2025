package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLineParser(t *testing.T) {
	op1 := lineParser("R5")
	op2 := lineParser("L60")

	assert.Equal(t, Operation{
		direction: "R",
		distance:  5,
	}, op1)

	assert.Equal(t, Operation{
		direction: "L",
		distance:  60,
	}, op2)

	assert.Panics(t, func() { lineParser("RR") })
}

func TestCreateDial(t *testing.T) {
	// Asserting that the dial is correctly initialized
	dial := CreateDial()
	assert.Len(t, dial, 100)
	assert.Equal(t, dial[0].position, 0)
	assert.Equal(t, dial[99].position, 99)
	assert.Equal(t, dial[42].position, 42)
	assert.Equal(t, dial[1].next, dial[2])
	assert.Equal(t, dial[2].previous, dial[1])
	assert.Equal(t, dial[0].previous, dial[99])
	assert.Equal(t, dial[99].next, dial[0])
}

func TestDay1Part1Sample(t *testing.T) {
	visits, _ := Day1("../inputs/day01-sample.txt")
	assert.Equal(t, 3, visits)
}

func TestDay1Part1(t *testing.T) {
	visits, _ := Day1("../inputs/day01.txt")
	assert.Equal(t, 989, visits)
}

func TestDay1Part2Sample(t *testing.T) {
	_, passes := Day1("../inputs/day01-sample.txt")
	assert.Equal(t, 6, passes)
}

func TestDay1Part2(t *testing.T) {
	_, passes := Day1("../inputs/day01.txt")
	assert.Equal(t, 5941, passes)
}
