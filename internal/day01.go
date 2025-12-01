package internal

import (
	"fmt"
	"strconv"
)

type Operation struct {
	direction string
	distance  int
}

type Position struct {
	position int
	visits   int
	next     *Position
	previous *Position
}

func (p *Position) Visit() {
	p.visits++
}

func (p *Position) Perform(op Operation) *Position {
	turnsRemaining := op.distance
	current := p

	for turnsRemaining > 0 {
		if op.direction == "R" {
			current = current.next
		} else {
			current = current.previous
		}
		turnsRemaining--
	}
	current.Visit()
	return current
}

func CreateDial() []*Position {
	dialPositions := make([]*Position, 100)

	for i := 0; i < 100; i++ {
		position := Position{position: i, visits: 0}
		dialPositions[i] = &position
	}

	for i := 0; i < 100; i++ {
		if i == 99 {
			dialPositions[i].next = dialPositions[0]
			dialPositions[0].previous = dialPositions[99]
		} else {
			dialPositions[i].next = dialPositions[i+1]
			dialPositions[i+1].previous = dialPositions[i]
		}
	}

	return dialPositions
}

func lineParser(line string) Operation {
	return Operation{
		direction: line[:1],
		distance:  Must(strconv.Atoi(line[1:])),
	}
}

func Day1Part1(filePath string) int {
	channel := make(chan Operation)

	go readAdventInputToChannel[Operation](channel, filePath, lineParser)

	dial := CreateDial()

	currentPosition := dial[50]

	for operation := range channel {
		currentPosition = currentPosition.Perform(operation)
	}

	fmt.Println("Number of times 0 was visited: ", dial[0].visits)
	return dial[0].visits
}
