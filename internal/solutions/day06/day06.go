package day06

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/AlexeyYurko/advent-of-code-2026/internal/aoc"
)

type Solver struct {
	connections map[int][]int
}

func New() *Solver {
	input, _ := os.ReadFile(filepath.Join("internal", "solutions", "day06", "input.txt"))

	return &Solver{connections: parseConnections(string(input))}
}

func (s *Solver) Part1() (any, error) {
	center := 0
	minimumEccentricity := math.MaxInt

	for light := range s.connections {
		eccentricity := findEccentricity(s.connections, light)
		if eccentricity < minimumEccentricity {
			center = light
			minimumEccentricity = eccentricity
		}
	}

	return center, nil
}

func (s *Solver) Part2() (any, error) {
	grid := gridCoordinates(s.connections)
	targets := [3]aoc.Point{{X: 47, Y: 30}, {X: 29, Y: 59}, {X: 56, Y: 35}}
	coordinate := orientedCoordinate(grid, 2026, targets)

	return fmt.Sprintf("%d,%d", coordinate.X, coordinate.Y), nil
}

func parseConnections(input string) map[int][]int {
	connections := make(map[int][]int)

	for line := range strings.SplitSeq(strings.TrimSpace(input), "\n") {
		left, right, _ := strings.Cut(line, "-")
		light, _ := strconv.Atoi(left)
		if _, exists := connections[light]; !exists {
			connections[light] = nil
		}

		for value := range strings.SplitSeq(right, ",") {
			connectedLight, _ := strconv.Atoi(value)
			connections[light] = append(connections[light], connectedLight)
			connections[connectedLight] = append(connections[connectedLight], light)
		}
	}

	return connections
}

func findEccentricity(connections map[int][]int, start int) int {
	maximumDistance := 0
	for _, distance := range findDistances(connections, start) {
		maximumDistance = max(maximumDistance, distance)
	}

	return maximumDistance
}

func findDistances(connections map[int][]int, start int) map[int]int {
	distances := map[int]int{start: 0}
	queue := []int{start}

	for head := 0; head < len(queue); head++ {
		light := queue[head]
		for _, connectedLight := range connections[light] {
			if _, visited := distances[connectedLight]; visited {
				continue
			}

			distances[connectedLight] = distances[light] + 1
			queue = append(queue, connectedLight)
		}
	}

	return distances
}

func gridCoordinates(connections map[int][]int) map[int]aoc.Point {
	corners := make([]int, 0, 4)
	for light, connectedLights := range connections {
		if len(connectedLights) == 2 {
			corners = append(corners, light)
		}
	}

	origin := corners[0]
	originDistances := findDistances(connections, origin)
	span := math.MaxInt
	for _, corner := range corners[1:] {
		span = min(span, originDistances[corner])
	}

	adjacentCorners := make([]int, 0, 2)
	for _, corner := range corners[1:] {
		if originDistances[corner] == span {
			adjacentCorners = append(adjacentCorners, corner)
		}
	}

	xDistances := findDistances(connections, adjacentCorners[0])
	yDistances := findDistances(connections, adjacentCorners[1])
	coordinates := make(map[int]aoc.Point, len(connections))
	for light := range connections {
		coordinates[light] = aoc.Point{
			X: (originDistances[light] + yDistances[light] - span) / 2,
			Y: (originDistances[light] + xDistances[light] - span) / 2,
		}
	}

	return coordinates
}

func orientedCoordinate(grid map[int]aoc.Point, light int, targets [3]aoc.Point) aoc.Point {
	sourceVectorX := float64(grid[2].X - grid[1].X)
	sourceVectorY := float64(grid[2].Y - grid[1].Y)
	targetVectorX := float64(targets[1].X - targets[0].X)
	targetVectorY := float64(targets[1].Y - targets[0].Y)
	sourcePerpendicularX := -sourceVectorY
	sourcePerpendicularY := sourceVectorX
	targetPerpendicularX := -targetVectorY
	targetPerpendicularY := targetVectorX

	sourceThirdX := float64(grid[3].X - grid[1].X)
	sourceThirdY := float64(grid[3].Y - grid[1].Y)
	targetThirdX := float64(targets[2].X - targets[0].X)
	targetThirdY := float64(targets[2].Y - targets[0].Y)
	direction := 1.0
	if dot(sourceThirdX, sourceThirdY, sourcePerpendicularX, sourcePerpendicularY)*
		dot(targetThirdX, targetThirdY, targetPerpendicularX, targetPerpendicularY) < 0 {
		direction = -1
	}

	sourceDeltaX := float64(grid[light].X - grid[1].X)
	sourceDeltaY := float64(grid[light].Y - grid[1].Y)
	sourceLengthSquared := dot(sourceVectorX, sourceVectorY, sourceVectorX, sourceVectorY)
	along := dot(sourceDeltaX, sourceDeltaY, sourceVectorX, sourceVectorY) / sourceLengthSquared
	across := dot(sourceDeltaX, sourceDeltaY, sourcePerpendicularX, sourcePerpendicularY) / sourceLengthSquared

	return aoc.Point{
		X: int(math.Round(float64(targets[0].X) + along*targetVectorX + direction*across*targetPerpendicularX)),
		Y: int(math.Round(float64(targets[0].Y) + along*targetVectorY + direction*across*targetPerpendicularY)),
	}
}

func dot(ax, ay, bx, by float64) float64 {
	return ax*bx + ay*by
}
