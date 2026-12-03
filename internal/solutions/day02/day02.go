package day02

import (
	"os"
	"path/filepath"
)

var waypointPattern = []rune{'r', 'o', 'y', 'g', 'b', 'v'}
var waypointPatternLen = len(waypointPattern)

type Solver struct {
	programme []rune
}

func New() *Solver {
	input, _ := os.ReadFile(filepath.Join("internal", "solutions", "day02", "input.txt"))
	s := &Solver{}
	s.programme = []rune(string(input))
	return s
}

func (s *Solver) Part1() (any, error) {
	pointer := 0
	counter := 0
	for _, ch := range s.programme {
		for {
			pointer++
			counter++
			if pointer == len(waypointPattern) {
				pointer = 0
			}
			if waypointPattern[pointer] != ch {
				continue
			} else {
				break
			}
		}
	}

	return counter, nil
}

func (s *Solver) Part2() (any, error) {
	counts := make([]int, waypointPatternLen)

	for _, ch := range s.programme {
		for i, color := range waypointPattern {
			if ch == color {
				counts[i]++
				break
			}
		}
	}

	pointer := 0
	counter := 0

	for remaining := len(s.programme); remaining > 0; remaining-- {
		bestDistance := -1
		bestPointer := -1
		for i, count := range counts {
			if count == 0 {
				continue
			}
			distance := (i - pointer + waypointPatternLen) % waypointPatternLen
			if distance == 0 {
				distance = waypointPatternLen
			}

			if distance > bestDistance {
				bestDistance = distance
				bestPointer = i
			}
		}

		counter += bestDistance
		counts[bestPointer]--
		pointer = bestPointer
	}

	return counter, nil

}
