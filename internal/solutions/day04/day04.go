package day04

import (
	"os"
	"path/filepath"
	"strings"
)

type Solver struct {
	barcodes []string
}

func New() *Solver {
	input, _ := os.ReadFile(filepath.Join("internal", "solutions", "day04", "input.txt"))

	s := &Solver{}
	s.barcodes = strings.Split(strings.TrimSpace(string(input)), "\n")

	return s
}

func (s *Solver) Part1() (any, error) {
	counter := 0

	for _, barcode := range s.barcodes {
		counter += minimumInstructions(barcode)
	}

	return counter, nil
}

func (s *Solver) Part2() (any, error) {
	barcode := strings.Join(s.barcodes, "")

	return minimumInstructions(barcode), nil
}

func minimumInstructions(barcode string) int {
	for instructionCount := 1; instructionCount <= len(barcode); instructionCount++ {
		if canPrint(barcode, instructionCount) {
			return instructionCount
		}
	}

	return len(barcode)
}

func canPrint(barcode string, instructionCount int) bool {
	for first := range instructionCount {
		knownColor := byte('?')

		for i := first; i < len(barcode); i += instructionCount {
			color := barcode[i]
			if color == '?' {
				continue
			}

			if knownColor == '?' {
				knownColor = color
				continue
			}

			if color != knownColor {
				return false
			}
		}
	}

	return true
}
