package internal

import (
	"bufio"
	"log"
	"os"
)

type LineParser[T any] func(string) T

func readAdventInputToChannel[T any](ch chan<- T, filePath string, lineParser LineParser[T]) {
	file, err := os.Open(filePath)

	if err != nil {
		log.Fatalf("failed to open file: %s", err)
	}

	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			log.Fatalf("failed to close file: %s", err)
		}
		close(ch)
	}(file)

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		ch <- lineParser(line)
	}

	if err := scanner.Err(); err != nil {
		log.Fatalf("error reading file: %s", err)
	}
}
