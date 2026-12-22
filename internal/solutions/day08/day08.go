package day08

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Solver struct {
	seed           string
	passwordStart  int
	passwordLength int
}

func New() *Solver {
	input, _ := os.ReadFile(filepath.Join("internal", "solutions", "day08", "input.txt"))

	s := &Solver{}
	for line := range strings.SplitSeq(strings.TrimSpace(string(input)), "\n") {
		switch {
		case strings.HasPrefix(line, "Seed: "):
			s.seed = strings.TrimPrefix(line, "Seed: ")
		case strings.HasPrefix(line, "Password start: "):
			s.passwordStart, _ = strconv.Atoi(strings.TrimPrefix(line, "Password start: "))
		case strings.HasPrefix(line, "Password length: "):
			s.passwordLength, _ = strconv.Atoi(strings.TrimPrefix(line, "Password length: "))
		}
	}

	return s
}

func (s *Solver) Part1() (any, error) {
	return passwordAt(s.seed, int64(s.passwordStart), s.passwordLength), nil
}

func (s *Solver) Part2() (any, error) {
	start := int64(s.passwordStart) + 100000000000000
	return passwordAt(s.seed, start, s.passwordLength), nil
}

func passwordAt(seed string, start int64, length int) string {
	password := make([]byte, length)
	for i := range password {
		password[i] = extendedLetter(seed, start+int64(i))
	}

	return string(password)
}

func extendedLetter(seed string, position int64) byte {
	seedLength := int64(len(seed))
	for position > seedLength {
		low, high := int64(0), int64(1)
		for extendedLength(high, seedLength) < position {
			high *= 2
		}
		for low+1 < high {
			middle := low + (high-low)/2
			if extendedLength(middle, seedLength) < position {
				low = middle
			} else {
				high = middle
			}
		}

		position = extendedLength(high-1, seedLength) + 2*high - position
	}

	return seed[position-1]
}

func extendedLength(step, seedLength int64) int64 {
	return seedLength + step*(step+1)/2
}
