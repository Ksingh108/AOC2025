package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	// Open the input file containing dial instructions
	file, err := os.Open("safe combo.txt")
	if err != nil {
		fmt.Println("Error opening file: ", err)
		return
	}
	defer file.Close()

	// Read all instructions from file
	var instructions []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			instructions = append(instructions, line)
		}
	}

	// Call the function to count zero crossings
	result := CountZeroCrossings(instructions)
	fmt.Println("Number of times the dial landed/passed on 0: ", result)
}

// CountZeroCrossings calculates how many times the dial points at 0 given a start and a list of instructions
func CountZeroCrossings(instructions []string) int {
	dial := 50
	zeroCount := 0
	for _, line := range instructions {
		dir := line[0]
		steps, err := strconv.Atoi(strings.TrimSpace(line[1:]))
		if err != nil {
			continue
		}
		passes := 0
		switch dir {
		case 'L':
			first := dial % 100
			if first == 0 {
				first = 100 // skip starting position
			}
			if steps >= first {
				passes = 1 + (steps-first)/100
			}
			dial = (dial - steps) % 100
			if dial < 0 {
				dial += 100
			}
		case 'R':
			first := (100 - dial) % 100
			if first == 0 {
				first = 100 // skip starting position
			}
			if steps >= first {
				passes = 1 + (steps-first)/100
			}
			dial = (dial + steps) % 100
		}
		zeroCount += passes
	}
	return zeroCount
}
