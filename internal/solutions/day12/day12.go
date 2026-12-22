package day12

import (
	"math"
	"os"
	"path/filepath"
	"strings"
)

const infiniteDistance = int64(math.MaxInt64 / 4)

type room struct {
	recursive []string
	mundane   []string
}

type Solver struct {
	rooms map[byte]room
}

func New() *Solver {
	input, _ := os.ReadFile(filepath.Join("internal", "solutions", "day12", "input.txt"))

	return &Solver{rooms: parseRooms(string(input))}
}

func parseRooms(input string) map[byte]room {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	rooms := make(map[byte]room)
	for i := 0; i < len(lines); {
		if !strings.HasPrefix(lines[i], "Room \"") {
			i++
			continue
		}
		name := lines[i][6]
		i++
		for i < len(lines) && lines[i] == "" {
			i++
		}
		recursive := make([]string, 0)
		for i < len(lines) && lines[i] != "" {
			recursive = append(recursive, lines[i])
			i++
		}
		for i < len(lines) && lines[i] == "" {
			i++
		}
		mundane := make([]string, 0)
		for i < len(lines) && lines[i] != "" {
			mundane = append(mundane, lines[i])
			i++
		}
		rooms[name] = room{recursive: recursive, mundane: mundane}
	}

	return rooms
}

func (s *Solver) Part1() (any, error) {
	return shortestRecursivePath(s.rooms, 'T', 8), nil
}

func (s *Solver) Part2() (any, error) {
	return 0, nil
}

func shortestRecursivePath(rooms map[byte]room, start byte, expansions int) int64 {
	current := make(map[byte]sparseMatrix, len(rooms))
	for name, r := range rooms {
		current[name] = denseToSparse(mundaneDistances(r.mundane))
	}

	side := 1
	for range expansions + 1 {
		next := make(map[byte]sparseMatrix, len(rooms))
		for name, r := range rooms {
			next[name] = composeSparseMatrix(r.recursive, current, side)
		}
		current = next
		side *= len(rooms[start].recursive)
	}

	return sparseLeftRight(current[start], side)
}

func mundaneDistances(grid []string) []int64 {
	size := len(grid)
	portals := []gridPoint{findPortal(grid, 0), findPortal(grid, 1), findPortal(grid, 2), findPortal(grid, 3)}
	distances := make([]int64, 16)
	for i := range distances {
		distances[i] = infiniteDistance
	}
	for start, portal := range portals {
		queue := []gridPoint{portal}
		cellDistances := map[gridPoint]int{portal: 0}
		for head := 0; head < len(queue); head++ {
			current := queue[head]
			for _, delta := range [4]gridPoint{{-1, 0}, {0, 1}, {1, 0}, {0, -1}} {
				next := gridPoint{current.row + delta.row, current.col + delta.col}
				if next.row < 0 || next.row >= size || next.col < 0 || next.col >= size || grid[next.row][next.col] == '#' {
					continue
				}
				if _, found := cellDistances[next]; found {
					continue
				}
				cellDistances[next] = cellDistances[current] + 1
				queue = append(queue, next)
			}
		}
		for end, target := range portals {
			if distance, found := cellDistances[target]; found {
				distances[start*4+end] = int64(distance)
			}
		}
	}

	return distances
}

type gridPoint struct {
	row int
	col int
}

func findPortal(grid []string, side int) gridPoint {
	last := len(grid) - 1
	for i := range grid {
		candidates := [4]gridPoint{{0, i}, {i, last}, {last, i}, {i, 0}}
		point := candidates[side]
		if grid[point.row][point.col] == '.' {
			return point
		}
	}
	return gridPoint{}
}

type weightedEdge struct {
	to     int
	weight int64
}

type distanceQueueItem struct {
	node     int
	distance int64
}
type distancePriorityQueue []distanceQueueItem

func (q distancePriorityQueue) Len() int { return len(q) }
func (q distancePriorityQueue) Less(i, j int) bool {
	return q[i].distance < q[j].distance
}
func (q distancePriorityQueue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *distancePriorityQueue) Push(value any) {
	*q = append(*q, value.(distanceQueueItem))
}
func (q *distancePriorityQueue) Pop() any {
	old := *q
	last := len(old) - 1
	value := old[last]
	*q = old[:last]
	return value
}
