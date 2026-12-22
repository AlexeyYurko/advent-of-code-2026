package day10

import (
	"container/heap"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type Solver struct {
	regions [][]string
}

func New() *Solver {
	input, _ := os.ReadFile(filepath.Join("internal", "solutions", "day10", "input.txt"))

	return &Solver{regions: parseRegions(string(input))}
}

func parseRegions(input string) [][]string {
	blocks := strings.Split(strings.TrimSpace(input), "\n\n")
	regions := make([][]string, len(blocks))
	for i, block := range blocks {
		regions[i] = strings.Split(block, "\n")
	}

	return regions
}

func (s *Solver) Part1() (any, error) {
	product := 1
	for _, region := range s.regions {
		product *= minimumRegionInstructions(region)
	}

	return product, nil
}

func (s *Solver) Part2() (any, error) {
	product := 1
	for _, region := range s.regions {
		product *= minimumBroadcastInstructions(region)
	}

	return product, nil
}

func minimumBroadcastInstructions(region []string) int {
	height := len(region)
	width := len(region[0])
	walkable := make([]bool, height*width)
	robots := make([]int, 0)
	shelters := make(map[int]bool)
	for row, line := range region {
		for col := range width {
			position := row*width + col
			walkable[position] = line[col] != '#'
			switch line[col] {
			case '@':
				robots = append(robots, position)
			case 'S':
				shelters[position] = true
			}
		}
	}

	shelterDistances := make([]int, len(walkable))
	for i := range shelterDistances {
		shelterDistances[i] = -1
	}
	distanceQueue := make([]int, 0, len(shelters))
	for shelter := range shelters {
		shelterDistances[shelter] = 0
		distanceQueue = append(distanceQueue, shelter)
	}
	for head := 0; head < len(distanceQueue); head++ {
		position := distanceQueue[head]
		for direction := range 4 {
			neighbor := neighborInDirection(position, direction, width, height)
			if neighbor >= 0 && walkable[neighbor] && shelterDistances[neighbor] == -1 {
				shelterDistances[neighbor] = shelterDistances[position] + 1
				distanceQueue = append(distanceQueue, neighbor)
			}
		}
	}

	startHeuristic := broadcastHeuristic(robots, shelterDistances)
	if startHeuristic < 0 {
		return 0
	}
	queue := &broadcastPriorityQueue{{positions: robots, priority: startHeuristic}}
	bestDistances := map[string]int{positionsKey(robots): 0}

	for queue.Len() > 0 {
		state := heap.Pop(queue).(broadcastSearchState)
		key := positionsKey(state.positions)
		if bestDistance, found := bestDistances[key]; !found || state.distance > bestDistance {
			continue
		}
		heuristic := broadcastHeuristic(state.positions, shelterDistances)
		if heuristic == 0 {
			return state.distance
		}

		for direction := range 4 {
			next := broadcastMove(state.positions, direction, walkable, width, height)
			if next == nil {
				continue
			}
			nextHeuristic := broadcastHeuristic(next, shelterDistances)
			if nextHeuristic < 0 {
				continue
			}

			nextDistance := state.distance + 1
			nextKey := positionsKey(next)
			if bestDistance, found := bestDistances[nextKey]; found && nextDistance >= bestDistance {
				continue
			}
			bestDistances[nextKey] = nextDistance
			heap.Push(queue, broadcastSearchState{
				positions: next,
				distance:  nextDistance,
				priority:  nextDistance + nextHeuristic,
			})
		}
	}

	return 0
}

type broadcastSearchState struct {
	positions []int
	distance  int
	priority  int
}

type broadcastPriorityQueue []broadcastSearchState

func (q broadcastPriorityQueue) Len() int { return len(q) }
func (q broadcastPriorityQueue) Less(i, j int) bool {
	if q[i].priority == q[j].priority {
		return q[i].distance > q[j].distance
	}
	return q[i].priority < q[j].priority
}
func (q broadcastPriorityQueue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *broadcastPriorityQueue) Push(value any) {
	*q = append(*q, value.(broadcastSearchState))
}
func (q *broadcastPriorityQueue) Pop() any {
	old := *q
	last := len(old) - 1
	value := old[last]
	*q = old[:last]
	return value
}

func broadcastHeuristic(positions []int, shelterDistances []int) int {
	maximum := 0
	for _, position := range positions {
		if shelterDistances[position] < 0 {
			return -1
		}
		maximum = max(maximum, shelterDistances[position])
	}

	return maximum
}

func broadcastMove(positions []int, direction int, walkable []bool, width, height int) []int {
	next := make([]int, len(positions))
	for i, position := range positions {
		neighbor := neighborInDirection(position, direction, width, height)
		next[i] = position
		if neighbor >= 0 && walkable[neighbor] {
			next[i] = neighbor
		}
	}

	for i := range next {
		for j := range i {
			if next[i] == next[j] {
				return nil
			}
		}
	}

	return next
}

func neighborInDirection(position, direction, width, height int) int {
	row, col := position/width, position%width
	switch direction {
	case 0:
		if row > 0 {
			return position - width
		}
	case 1:
		if col+1 < width {
			return position + 1
		}
	case 2:
		if row+1 < height {
			return position + width
		}
	case 3:
		if col > 0 {
			return position - 1
		}
	}

	return -1
}

func minimumRegionInstructions(region []string) int {
	height := len(region)
	width := len(region[0])
	walkable := make([]bool, height*width)
	visited := make([]bool, len(walkable))
	for row, line := range region {
		for col := range width {
			walkable[row*width+col] = line[col] != '#'
		}
	}

	total := 0
	for row := range region {
		for col := range width {
			start := row*width + col
			if !walkable[start] || visited[start] {
				continue
			}

			robots := make([]int, 0)
			shelters := make(map[int]bool)
			queue := []int{start}
			visited[start] = true
			for head := 0; head < len(queue); head++ {
				position := queue[head]
				r, c := position/width, position%width
				switch region[r][c] {
				case '@':
					robots = append(robots, position)
				case 'S':
					shelters[position] = true
				}

				for direction := range 4 {
					neighbor := neighborInDirection(position, direction, width, height)
					if neighbor >= 0 && walkable[neighbor] && !visited[neighbor] {
						visited[neighbor] = true
						queue = append(queue, neighbor)
					}
				}
			}

			total += minimumComponentInstructions(robots, shelters, walkable, width, height)
		}
	}

	return total
}

func minimumComponentInstructions(robots []int, shelters map[int]bool, walkable []bool, width, height int) int {
	distances := map[string]int{positionsKey(robots): 0}
	queue := [][]int{append([]int(nil), robots...)}

	for head := 0; head < len(queue); head++ {
		positions := queue[head]
		distance := distances[positionsKey(positions)]
		atShelters := true
		for _, position := range positions {
			if !shelters[position] {
				atShelters = false
				break
			}
		}
		if atShelters {
			return distance
		}

		for robot, position := range positions {
			for direction := range 4 {
				neighbor := neighborInDirection(position, direction, width, height)
				if neighbor < 0 || !walkable[neighbor] || slices.Contains(positions, neighbor) {
					continue
				}

				next := append([]int(nil), positions...)
				next[robot] = neighbor
				key := positionsKey(next)
				if _, found := distances[key]; found {
					continue
				}
				distances[key] = distance + 1
				queue = append(queue, next)
			}
		}
	}

	return 0
}

func positionsKey(positions []int) string {
	key := make([]byte, 4*len(positions))
	for i, position := range positions {
		binary.LittleEndian.PutUint32(key[4*i:], uint32(position))
	}

	return string(key)
}
