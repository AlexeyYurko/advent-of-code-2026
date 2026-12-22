package day07

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/AlexeyYurko/advent-of-code-2026/internal/aoc"
)

type Solver struct {
	instructions map[string]string
	equations    []equation
}

type equation struct {
	coefficients map[string]int
	constant     aoc.Point
}

func New() *Solver {
	input, _ := os.ReadFile(filepath.Join("internal", "solutions", "day07", "input.txt"))

	return newSolver(string(input))
}

func newSolver(input string) *Solver {
	solver := &Solver{instructions: make(map[string]string)}
	for line := range strings.SplitSeq(strings.TrimSpace(input), "\n") {
		name, expression, found := strings.Cut(line, " is ")
		if !found {
			continue
		}
		solver.instructions[name] = expression

		e := equation{coefficients: make(map[string]int)}
		switch {
		case strings.HasPrefix(expression, "at "):
			e.coefficients[name] = 1
			e.constant, _ = parsePoint(strings.TrimPrefix(expression, "at "))
		case strings.Contains(expression, " from "):
			offsetText, source, _ := strings.Cut(expression, " from ")
			e.coefficients[name] = 1
			e.coefficients[source] = -1
			e.constant, _ = parsePoint(offsetText)
		case strings.HasPrefix(expression, "between "):
			endpoints := strings.TrimPrefix(expression, "between ")
			first, second, _ := strings.Cut(endpoints, " and ")
			e.coefficients[name] = 2
			e.coefficients[first] = -1
			e.coefficients[second] = -1
		}
		solver.equations = append(solver.equations, e)
	}

	return solver
}

func (s *Solver) Part1() (any, error) {
	shovel, err := resolveLocation("SHOVEL", s.instructions, make(map[string]aoc.Point))
	if err != nil {
		return nil, err
	}

	return fmt.Sprintf("%d,%d", shovel.X, shovel.Y), nil
}

func (s *Solver) Part2() (any, error) {
	x, err := solveLocation(s.equations, "X")
	if err != nil {
		return nil, err
	}

	return fmt.Sprintf("%d,%d", x.X, x.Y), nil
}

type linearRow struct {
	coefficients map[int]float64
	x            float64
	y            float64
}

func solveLocation(equations []equation, target string) (aoc.Point, error) {
	nameSet := make(map[string]bool)
	for _, e := range equations {
		for name := range e.coefficients {
			nameSet[name] = true
		}
	}
	names := make([]string, 0, len(nameSet))
	for name := range nameSet {
		names = append(names, name)
	}
	sort.Strings(names)
	indices := make(map[string]int, len(names))
	for i, name := range names {
		indices[name] = i
	}

	rows := make(map[int]*linearRow)
	for _, e := range equations {
		row := &linearRow{
			coefficients: make(map[int]float64, len(e.coefficients)),
			x:            float64(e.constant.X),
			y:            float64(e.constant.Y),
		}
		for name, coefficient := range e.coefficients {
			row.coefficients[indices[name]] = float64(coefficient)
		}

		for {
			pivot := -1
			for column := range row.coefficients {
				if _, found := rows[column]; found && (pivot == -1 || column < pivot) {
					pivot = column
				}
			}
			if pivot == -1 {
				break
			}
			subtractRow(row, rows[pivot], row.coefficients[pivot])
		}

		if len(row.coefficients) == 0 {
			if math.Abs(row.x) > 1e-9 || math.Abs(row.y) > 1e-9 {
				return aoc.Point{}, fmt.Errorf("inconsistent location instructions")
			}
			continue
		}

		pivot := math.MaxInt
		for column := range row.coefficients {
			pivot = min(pivot, column)
		}
		scale := 1 / row.coefficients[pivot]
		for column, coefficient := range row.coefficients {
			row.coefficients[column] = coefficient * scale
		}
		row.x *= scale
		row.y *= scale

		for _, existingRow := range rows {
			if factor, found := existingRow.coefficients[pivot]; found {
				subtractRow(existingRow, row, factor)
			}
		}
		rows[pivot] = row
	}

	targetIndex, found := indices[target]
	if !found {
		return aoc.Point{}, fmt.Errorf("location %s not found", target)
	}
	row, found := rows[targetIndex]
	if !found || len(row.coefficients) != 1 {
		return aoc.Point{}, fmt.Errorf("location %s is not uniquely determined", target)
	}

	return aoc.Point{X: int(math.Round(row.x)), Y: int(math.Round(row.y))}, nil
}

func subtractRow(row, other *linearRow, factor float64) {
	for column, coefficient := range other.coefficients {
		value := row.coefficients[column] - factor*coefficient
		if math.Abs(value) < 1e-9 {
			delete(row.coefficients, column)
		} else {
			row.coefficients[column] = value
		}
	}
	row.x -= factor * other.x
	row.y -= factor * other.y
}

func resolveLocation(name string, instructions map[string]string, cache map[string]aoc.Point) (aoc.Point, error) {
	if point, found := cache[name]; found {
		return point, nil
	}

	expression, found := instructions[name]
	if !found {
		return aoc.Point{}, fmt.Errorf("location %s not found", name)
	}

	var point aoc.Point
	var err error
	switch {
	case strings.HasPrefix(expression, "at "):
		point, err = parsePoint(strings.TrimPrefix(expression, "at "))
	case strings.Contains(expression, " from "):
		offsetText, source, _ := strings.Cut(expression, " from ")
		var offset aoc.Point
		offset, err = parsePoint(offsetText)
		if err != nil {
			break
		}

		var sourcePoint aoc.Point
		sourcePoint, err = resolveLocation(source, instructions, cache)
		point = sourcePoint.Add(offset)
	case strings.HasPrefix(expression, "between "):
		endpoints := strings.TrimPrefix(expression, "between ")
		first, second, _ := strings.Cut(endpoints, " and ")
		var firstPoint, secondPoint aoc.Point
		firstPoint, err = resolveLocation(first, instructions, cache)
		if err != nil {
			break
		}
		secondPoint, err = resolveLocation(second, instructions, cache)
		point = aoc.Point{X: (firstPoint.X + secondPoint.X) / 2, Y: (firstPoint.Y + secondPoint.Y) / 2}
	default:
		err = fmt.Errorf("invalid instruction for %s: %s", name, expression)
	}
	if err != nil {
		return aoc.Point{}, err
	}

	cache[name] = point
	return point, nil
}

func parsePoint(value string) (aoc.Point, error) {
	xText, yText, found := strings.Cut(value, ",")
	if !found {
		return aoc.Point{}, fmt.Errorf("invalid coordinates: %s", value)
	}

	x, err := strconv.Atoi(xText)
	if err != nil {
		return aoc.Point{}, fmt.Errorf("invalid x coordinate %q: %w", xText, err)
	}
	y, err := strconv.Atoi(yText)
	if err != nil {
		return aoc.Point{}, fmt.Errorf("invalid y coordinate %q: %w", yText, err)
	}

	return aoc.Point{X: x, Y: y}, nil
}
