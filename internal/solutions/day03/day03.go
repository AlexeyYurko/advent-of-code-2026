package day03

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/AlexeyYurko/advent-of-code-2026/internal/aoc"
)

type Solver struct {
	forest []string
}

func New() *Solver {
	input, _ := os.ReadFile(filepath.Join("internal", "solutions", "day03", "input.txt"))

	s := &Solver{}
	s.forest = strings.Split(strings.TrimSpace(string(input)), "\n")

	return s
}

func (s *Solver) Part1() (any, error) {
	counter := 0

	height := len(s.forest)
	width := len(s.forest[0])

	for row := range height {
		for col := range width {
			if s.forest[row][col] != '#' {
				continue
			}

			for size := 1; row+size < height && col+size < width; size++ {
				if s.forest[row][col+size] == '#' &&
					s.forest[row+size][col] == '#' &&
					s.forest[row+size][col+size] == '#' {

					counter++
				}
			}
		}
	}

	return counter, nil
}

func (s *Solver) Part2() (any, error) {
	trees := make([]aoc.Point, 0)
	treeMap := make(map[aoc.Point]bool)

	for y, row := range s.forest {
		for x, ch := range row {
			if ch == '#' {
				p := aoc.Point{x, y}
				trees = append(trees, p)
				treeMap[p] = true
			}
		}
	}

	counter := 0

	for _, a := range trees {
		for _, b := range trees {
			if a == b {
				continue
			}

			c := aoc.Point{
				X: b.X - (b.Y - a.Y),
				Y: b.Y + (b.X - a.X),
			}
			d := aoc.Point{
				X: a.X - (b.Y - a.Y),
				Y: a.Y + (b.X - a.X),
			}

			if treeMap[c] && treeMap[d] {
				counter++
			}
		}
	}

	return counter / 4, nil
}
