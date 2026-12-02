package day01

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Solver struct {
	counter map[int]int
}

func New() *Solver {
	input, _ := os.ReadFile(filepath.Join("internal", "solutions", "day01", "input.txt"))
	s := &Solver{}
	s.counter, _ = prepareData(string(input))
	return s
}

type Pair struct {
	Key int
	Val int
}

func prepareData(s string) (map[int]int, error) {
	counter := make(map[int]int)

	for line := range strings.SplitSeq(s, "\n") {
		containerID, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("error converting line: %s", line)
		}
		counter[containerID]++
	}

	return counter, nil

}

func (s *Solver) Part1() (any, error) {

	var top [3]Pair
	for k, v := range s.counter {
		for i := range top {
			if v <= top[i].Val {
				continue
			}
			copy(top[i+1:], top[i:])
			top[i] = Pair{Key: k, Val: v}
			break
		}
	}
	return top[0].Key * top[1].Key * top[2].Key, nil
}

func (s *Solver) Part2() (any, error) {
	var lower [3]Pair
	for i := range lower {
		lower[i].Val = math.MaxInt
	}
	for k, v := range s.counter {
		for i := range lower {
			if v >= lower[i].Val {
				continue
			}
			copy(lower[i+1:], lower[i:])
			lower[i] = Pair{Key: k, Val: v}
			break
		}
	}
	return lower[0].Key * lower[1].Key * lower[2].Key, nil
}
