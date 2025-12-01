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
		// Print error if file cannot be opened
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close() // Ensure file is closed after processing

	// Create a scanner to read the file line by line
	scanner := bufio.NewScanner(file)
	dial := 50     // Initial dial position
	zeroCount := 0 // Counter for how many times dial lands on 0

	// Process each line in the input file
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text()) // Remove leading/trailing whitespace
		if line == "" {
			continue // Skip empty lines
		}
		dir := line[0]                                          // First character is direction ('L' or 'R')
		steps, err := strconv.Atoi(strings.TrimSpace(line[1:])) // Parse number of steps
		if err != nil {
			// Print error for invalid line format
			fmt.Println("Invalid line:", line)
			continue
		}

		// Adjust dial position based on direction
		if dir == 'L' {
			dial = (dial - steps) % 100 // Turn dial left
			if dial < 0 {
				dial += 100 // Ensure dial stays within 0-99
			}
		} else if dir == 'R' {
			dial = (dial + steps) % 100 // Turn dial right
		} else {
			// Print error for invalid direction
			fmt.Println("Invalid direction:", dir)
			continue
		}

		// Check if dial lands on 0
		if dial == 0 {
			zeroCount++
		}
	}

	// Check for scanner errors after reading file
	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
	}

	// Output the result
	fmt.Println("Number of times the dial landed on 0:", zeroCount)
}
