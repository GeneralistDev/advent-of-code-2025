package internal

import (
	"maps"
	"os"
	"strconv"
	"strings"
)

type Range struct {
	low, high int
}

func ReadInput(filePath string) []Range {
	fileContentsBytes := Must(os.ReadFile(filePath))
	fileContents := string(fileContentsBytes)
	rangeStrings := strings.Split(fileContents, ",")

	var ranges []Range

	for _, rangeString := range rangeStrings {
		parts := strings.Split(rangeString, "-")
		ranges = append(ranges, Range{
			low:  Must(strconv.Atoi(parts[0])),
			high: Must(strconv.Atoi(parts[1])),
		})
	}

	return ranges
}

func SearchRangePart1(theRange Range) []int {
	invalidNumbers := []int{}
	for i := theRange.low; i <= theRange.high; i++ {
		numberAsString := strconv.Itoa(i)

		if len(numberAsString)%2 != 0 { // even number of digits
			continue
		}

		half := len(numberAsString) / 2

		if numberAsString[:half] == numberAsString[half:] {
			// Number with repeating patterns found
			invalidNumbers = append(invalidNumbers, i)
		}
	}

	return invalidNumbers
}

func SearchRangePart2(theRange Range) []int {
	invalidNumbersSet := map[int]bool{}
	for i := theRange.low; i <= theRange.high; i++ {
		numberAsString := strconv.Itoa(i)

		for j := 2; j <= len(numberAsString); j++ {
			if len(numberAsString)%j != 0 {
				// Not divisible by j
				continue
			}

			segmentLength := len(numberAsString) / j

			firstPart := numberAsString[:segmentLength]

			allPartsMatch := true

			for k := 2; k <= j; k++ {
				nextPart := numberAsString[segmentLength*(k-1) : segmentLength*k]
				if firstPart != nextPart {
					allPartsMatch = false
					break
				}
			}

			if allPartsMatch {
				// Number with repeating patterns found
				invalidNumbersSet[i] = true
			}
		}
	}

	var invalidNumbers []int

	for invalidNumber := range maps.Keys(invalidNumbersSet) {
		invalidNumbers = append(invalidNumbers, invalidNumber)
	}

	return invalidNumbers
}

func Day2(filePath string) int {
	ranges := ReadInput(filePath)

	invalidNumbers := []int{}

	for _, theRange := range ranges {
		invalidNumbers = append(invalidNumbers, SearchRangePart2(theRange)...)
	}

	sum := 0

	for _, invalidNumber := range invalidNumbers {
		sum += invalidNumber
	}

	println("invalid numbers sum:", sum)

	return sum
}
