package day09

import (
	"fmt"
	"math/bits"
	"os"
	"path/filepath"
	"strings"
)

const (
	up = 1 << iota
	right
	down
	left
)

const (
	vertical uint8 = 1 << iota
	horizontal
	cornerF
	corner7
	cornerL
	cornerJ
)

var traceShapes = [6]uint8{vertical, horizontal, cornerF, corner7, cornerL, cornerJ}
var traceSymbols = map[byte]uint8{'|': vertical, '-': horizontal, 'F': cornerF, '7': corner7, 'L': cornerL, 'J': cornerJ}
var basePrintTimes = [64]int{vertical: 2, horizontal: 3, cornerF: 5, corner7: 7, cornerL: 11, cornerJ: 13}
var directionShapes = [16]uint8{
	up:    vertical | cornerL | cornerJ,
	right: horizontal | cornerF | cornerL,
	down:  vertical | cornerF | corner7,
	left:  horizontal | corner7 | cornerJ,
}
var oppositeDirections = [16]int{up: down, right: left, down: up, left: right}
var directionSteps = [16][2]int{up: {-1, 0}, right: {0, 1}, down: {1, 0}, left: {0, -1}}

type Solver struct {
	board [][]uint8
}

func New() *Solver {
	input, _ := os.ReadFile(filepath.Join("internal", "solutions", "day09", "input.txt"))

	return &Solver{board: parseBoard(string(input))}
}

func parseBoard(input string) [][]uint8 {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	board := make([][]uint8, len(lines))
	for row, line := range lines {
		board[row] = make([]uint8, len(line))
		for col := range len(line) {
			switch line[col] {
			case '.':
				board[row][col] = vertical | horizontal | cornerF | corner7 | cornerL | cornerJ
			case '#':
				board[row][col] = 0
			default:
				board[row][col] = traceSymbols[line[col]]
			}
		}
	}

	return board
}

func (s *Solver) Part1() (any, error) {
	deduceTraces(s.board)

	return printTime(s.board), nil
}

func (s *Solver) Part2() (any, error) {
	board := cloneBoard(s.board)
	required := make([][]bool, len(board))
	traceCount := 0
	for row, line := range board {
		required[row] = make([]bool, len(line))
		for col, candidates := range line {
			required[row][col] = candidates != 0
			if candidates != 0 {
				traceCount++
			}
		}
	}

	if !solveSingleLoop(board, required, traceCount) {
		return nil, fmt.Errorf("no single-loop repair found")
	}

	return printTime(board), nil
}

func printTime(board [][]uint8) int {
	total := 0
	for row, line := range board {
		for col, candidates := range line {
			if candidates == 0 || candidates&(candidates-1) != 0 {
				continue
			}
			total += basePrintTimes[candidates] * (1 + row + 1000*col)
		}
	}

	return total
}

func cloneBoard(board [][]uint8) [][]uint8 {
	clone := make([][]uint8, len(board))
	for row := range board {
		clone[row] = append([]uint8(nil), board[row]...)
	}

	return clone
}

func solveSingleLoop(board [][]uint8, required [][]bool, traceCount int) bool {
	deduceTraces(board)

	width := len(board[0])
	parent := make([]int, len(board)*width)
	sizes := make([]int, len(parent))
	unresolved := 0
	branchRow, branchCol := -1, -1
	minimumCandidates := len(traceShapes) + 1
	for row, line := range board {
		for col, candidates := range line {
			index := row*width + col
			parent[index] = index
			if !required[row][col] {
				continue
			}
			if candidates == 0 {
				return false
			}
			sizes[index] = 1
			count := bits.OnesCount8(candidates)
			if count > 1 {
				unresolved++
				if count < minimumCandidates {
					minimumCandidates = count
					branchRow, branchCol = row, col
				}
			}
		}
	}

	for row, line := range board {
		for col, shape := range line {
			if !required[row][col] || shape&(shape-1) != 0 {
				continue
			}
			for _, direction := range [2]int{right, down} {
				if directionShapes[direction]&shape == 0 {
					continue
				}
				step := directionSteps[direction]
				neighborRow, neighborCol := row+step[0], col+step[1]
				if neighborRow >= len(board) || neighborCol >= width {
					return false
				}

				first := findRoot(parent, row*width+col)
				second := findRoot(parent, neighborRow*width+neighborCol)
				if first == second {
					return unresolved == 0 && sizes[first] == traceCount
				}
				if sizes[first] < sizes[second] {
					first, second = second, first
				}
				parent[second] = first
				sizes[first] += sizes[second]
			}
		}
	}
	if unresolved == 0 {
		return false
	}

	candidates := board[branchRow][branchCol]
	for _, shape := range traceShapes {
		if candidates&shape == 0 {
			continue
		}
		next := cloneBoard(board)
		next[branchRow][branchCol] = shape
		if solveSingleLoop(next, required, traceCount) {
			for row := range board {
				copy(board[row], next[row])
			}
			return true
		}
	}

	return false
}

func findRoot(parent []int, value int) int {
	if parent[value] != value {
		parent[value] = findRoot(parent, parent[value])
	}
	return parent[value]
}

func deduceTraces(board [][]uint8) {
	width := len(board[0])
	queue := make([]int, 0, len(board)*width)
	for row, line := range board {
		for col, candidates := range line {
			if candidates != 0 {
				queue = append(queue, row*width+col)
			}
		}
	}

	for head := 0; head < len(queue); head++ {
		row, col := queue[head]/width, queue[head]%width
		candidates := board[row][col]
		if candidates == 0 {
			continue
		}
		changed := false

		for _, direction := range [4]int{up, right, down, left} {
			step := directionSteps[direction]
			neighborRow := row + step[0]
			neighborCol := col + step[1]
			outside := neighborRow < 0 || neighborRow >= len(board) || neighborCol < 0 || neighborCol >= width
			neighborCandidates := uint8(0)
			if !outside {
				neighborCandidates = board[neighborRow][neighborCol]
			}

			allowed := candidates
			for _, shape := range traceShapes {
				if candidates&shape == 0 {
					continue
				}

				connects := directionShapes[direction]&shape != 0
				supported := false
				if outside || neighborCandidates == 0 {
					supported = !connects
				} else if connects {
					supported = neighborCandidates&directionShapes[oppositeDirections[direction]] != 0
				} else {
					supported = neighborCandidates&^directionShapes[oppositeDirections[direction]] != 0
				}
				if !supported {
					allowed &^= shape
				}
			}

			if allowed != candidates {
				board[row][col] = allowed
				candidates = allowed
				changed = true
			}
		}

		if changed {
			for _, direction := range [4]int{up, right, down, left} {
				step := directionSteps[direction]
				neighborRow := row + step[0]
				neighborCol := col + step[1]
				if neighborRow >= 0 && neighborRow < len(board) && neighborCol >= 0 && neighborCol < width && board[neighborRow][neighborCol] != 0 {
					queue = append(queue, neighborRow*width+neighborCol)
				}
			}
		}
	}
}
