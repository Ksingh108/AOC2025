package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println("Error opening input.txt:", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	total := 0
	// Process each input line: it contains comma-separated ranges.
	// Policy: abort the program (`return`) on the first malformed range or parse error.
	for scanner.Scan() {
		line := scanner.Text()

		// Split line into comma-separated range tokens. Simpler and more readable.
		ranges := strings.Split(line, ",")
		for _, token := range ranges {
			token = strings.TrimSpace(token)
			if token == "" {
				continue
			}

			// parseRange returns start,end or an error describing why parsing failed.
			s, e, perr := parseRange(token)
			if perr != nil {
				// print error to stderr and abort as per policy
				fmt.Fprintln(os.Stderr, perr)
				return
			}

			for i := s; i <= e; i++ {
				if isRepeatedSequence(i) {
					total += i
				}
			}
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading input.txt:", err)
		return
	}

	fmt.Println(total)
}

// Checks if n is a repeated sequence of digits (e.g., 55, 6464, 123123)
func isRepeatedSequence(n int) bool {
	s := strconv.Itoa(n)
	l := len(s)
	if l%2 != 0 {
		return false
	}
	half := l / 2
	return s[:half] == s[half:]
}

// parseRange parses a token of the form "start-end" (with optional spaces) and
// returns integer start and end. It validates that both sides are present and are
// valid integers. On error it returns a descriptive error (suitable for stderr).
func parseRange(tok string) (int, int, error) {
	dash := strings.IndexByte(tok, '-')
	if dash == -1 {
		return 0, 0, fmt.Errorf("malformed range: '%s'", tok)
	}
	startStr := strings.TrimSpace(tok[:dash])
	endStr := strings.TrimSpace(tok[dash+1:])
	if startStr == "" || endStr == "" {
		return 0, 0, fmt.Errorf("malformed range (empty start/end): '%s'", tok)
	}
	start, err := strconv.Atoi(startStr)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid start value in range '%s': %v", tok, err)
	}
	end, err := strconv.Atoi(endStr)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid end value in range '%s': %v", tok, err)
	}
	return start, end, nil
}
