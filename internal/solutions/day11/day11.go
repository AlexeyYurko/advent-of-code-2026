package day11

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type instruction struct {
	value          int64
	subtractFrom   bool
	condition      byte
	conditionValue int64
}

type Solver struct {
	instructions []instruction
}

func New() *Solver {
	input, _ := os.ReadFile(filepath.Join("internal", "solutions", "day11", "input.txt"))

	return &Solver{instructions: parseProgram(string(input))}
}

func parseProgram(input string) []instruction {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	program := make([]instruction, 0, len(lines))
	for _, line := range lines {
		fields := strings.Fields(line)
		instr := instruction{}
		if fields[2] == "acc" {
			instr.value, _ = strconv.ParseInt(fields[4], 10, 64)
		} else {
			instr.value, _ = strconv.ParseInt(fields[2], 10, 64)
			instr.subtractFrom = true
		}
		if len(fields) > 5 {
			instr.condition = fields[7][0]
			instr.conditionValue, _ = strconv.ParseInt(fields[8], 10, 64)
		}
		program = append(program, instr)
	}

	return program
}

func (s *Solver) Part1() (any, error) {
	return runProgram(s.instructions, 2026), nil
}

func (s *Solver) Part2() (any, error) {
	intervals := []interval{{low: 2026, high: 2026}}
	for _, v := range slices.Backward(s.instructions) {
		preimages := make([]interval, 0, 2*len(intervals))
		for _, output := range intervals {
			preimages = append(preimages, instructionPreimages(v, output)...)
		}
		intervals = mergeIntervals(preimages)
	}

	var count int64
	for _, possible := range intervals {
		count += possible.high - possible.low + 1
	}

	return count, nil
}

type interval struct {
	low  int64
	high int64
}

func instructionPreimages(instr instruction, output interval) []interval {
	transformed := interval{}
	if instr.subtractFrom {
		transformed = interval{low: instr.value - output.high, high: instr.value - output.low}
	} else {
		transformed = interval{low: output.low - instr.value, high: output.high - instr.value}
	}
	if instr.condition == 0 {
		if transformed.low <= transformed.high {
			return []interval{transformed}
		}
		return nil
	}

	executed := constrainToCondition(transformed, instr, true)
	skipped := constrainToCondition(output, instr, false)
	result := make([]interval, 0, 2)
	if executed.low <= executed.high {
		result = append(result, executed)
	}
	if skipped.low <= skipped.high {
		result = append(result, skipped)
	}

	return result
}

func constrainToCondition(input interval, instr instruction, whenTrue bool) interval {
	switch instr.condition {
	case '<':
		if whenTrue {
			input.high = min(input.high, instr.conditionValue-1)
		} else {
			input.low = max(input.low, instr.conditionValue)
		}
	case '>':
		if whenTrue {
			input.low = max(input.low, instr.conditionValue+1)
		} else {
			input.high = min(input.high, instr.conditionValue)
		}
	}

	return input
}

func mergeIntervals(intervals []interval) []interval {
	if len(intervals) == 0 {
		return nil
	}
	slices.SortFunc(intervals, func(a, b interval) int {
		return cmp.Compare(a.low, b.low)
	})

	merged := []interval{intervals[0]}
	for _, next := range intervals[1:] {
		last := &merged[len(merged)-1]
		if next.low <= last.high+1 {
			last.high = max(last.high, next.high)
		} else {
			merged = append(merged, next)
		}
	}

	return merged
}

func runProgram(program []instruction, accumulator int64) int64 {
	for _, instr := range program {
		switch instr.condition {
		case '<':
			if accumulator >= instr.conditionValue {
				continue
			}
		case '>':
			if accumulator <= instr.conditionValue {
				continue
			}
		}

		if instr.subtractFrom {
			accumulator = instr.value - accumulator
		} else {
			accumulator += instr.value
		}
	}

	return accumulator
}
