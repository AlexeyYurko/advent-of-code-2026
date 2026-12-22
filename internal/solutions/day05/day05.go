package day05

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Solver struct {
	buttons []string
}

func New() *Solver {
	input, _ := os.ReadFile(filepath.Join("internal", "solutions", "day05", "input.txt"))

	s := &Solver{}
	for button := range strings.FieldsSeq(string(input)) {
		s.buttons = append(s.buttons, strings.Trim(button, "[]"))
	}

	return s
}

func (s *Solver) Part1() (any, error) {
	return reachableSum(s.buttons, 3, 0), nil
}

func (s *Solver) Part2() (any, error) {
	return reachableSum(s.buttons, 0, 9999), nil
}

func reachableSum(buttons []string, maxPresses, maxValue int) int {
	reachable := map[int]bool{0: true}
	frontier := []int{0}

	for presses := 0; len(frontier) > 0 && (maxPresses == 0 || presses < maxPresses); presses++ {
		next := make([]int, 0)
		for _, value := range frontier {
			for _, button := range buttons {
				result := press(value, button)
				if maxValue > 0 && result > maxValue || reachable[result] {
					continue
				}

				reachable[result] = true
				next = append(next, result)
			}
		}
		frontier = next
	}

	sum := 0
	for value := range reachable {
		sum += value
	}

	return sum
}

func press(value int, button string) int {
	switch {
	case button == "oct":
		result, _ := strconv.Atoi(strconv.FormatInt(int64(value), 8))
		return result
	case button == "bksp":
		return value / 10
	case strings.HasPrefix(button, "*"):
		factor, _ := strconv.Atoi(button[1:])
		return value * factor
	case strings.HasPrefix(button, "/"):
		divisor, _ := strconv.Atoi(button[1:])
		return value / divisor
	case strings.Contains(button, "->"):
		from, to, _ := strings.Cut(button, "->")
		result, _ := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(value), from, to))
		return result
	default:
		result, _ := strconv.Atoi(strconv.Itoa(value) + button)
		return result
	}
}
