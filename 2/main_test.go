package main

import (
	"testing"
)

func TestParseRange(t *testing.T) {
	tests := []struct {
		tok       string
		wantStart int
		wantEnd   int
		wantErr   bool
	}{
		{"11-22", 11, 22, false},
		{" 95-115 ", 95, 115, false},
		{"998-1012", 998, 1012, false},
		{"1188511880-1188511890", 1188511880, 1188511890, false},
		{"", 0, 0, true},
		{"no-dash", 0, 0, true},
		{"-123", 0, 0, true},
		{"123-", 0, 0, true},
		{"12a-34", 0, 0, true},
	}

	for _, tt := range tests {
		start, end, err := parseRange(tt.tok)
		if (err != nil) != tt.wantErr {
			t.Fatalf("parseRange(%q) error = %v, wantErr %v", tt.tok, err, tt.wantErr)
		}
		if err == nil {
			if start != tt.wantStart || end != tt.wantEnd {
				t.Fatalf("parseRange(%q) = (%d,%d), want (%d,%d)", tt.tok, start, end, tt.wantStart, tt.wantEnd)
			}
		}
	}
}

func TestIsRepeatedSequence(t *testing.T) {
	tests := []struct {
		input    int
		expected bool
	}{
		{11, true},
		{22, true},
		{99, true},
		{1010, true},
		{1188511885, true},
		{222222, true},
		{446446, true},
		{38593859, true},
		{123123, true},
		{6464, true},
		{1234, false},
		{101, false},
		{12345, false},
		{123456, false},
	}
	for _, test := range tests {
		result := isRepeatedSequence(test.input)
		if result != test.expected {
			t.Errorf("isRepeatedSequence(%d) = %v; want %v", test.input, result, test.expected)
		}
	}
}