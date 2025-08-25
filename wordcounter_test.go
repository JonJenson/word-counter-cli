package main

import (
	"strings"
	"testing"
)

func TestCountWords(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{
			name:     "normal sentence",
			input:    "Go is fun",
			expected: 3,
		},
		{
			name:     "empty string",
			input:    "",
			expected: 0,
		},
		{
			name:     "single word",
			input:    "Hello",
			expected: 1,
		},
		{
			name:     "multiple spaces",
			input:    "Go   is    fun",
			expected: 3,
		},
		{
			name:     "tabs and spaces",
			input:    "Go\tis fun",
			expected: 3,
		},
		{
			name:     "newlines",
			input:    "Go\nis\nfun",
			expected: 3,
		},
		{
			name:     "mixed whitespace",
			input:    "Go \t\n is \n\t fun",
			expected: 3,
		},
		{
			name:     "leading and trailing whitespace",
			input:    "  Go is fun  ",
			expected: 3,
		},
		{
			name:     "only whitespace",
			input:    "   \t\n  ",
			expected: 0,
		},
		{
			name:     "punctuation with spaces",
			input:    "Go, is fun!",
			expected: 3,
		},
		{
			name:     "numbers and words",
			input:    "I have 3 apples",
			expected: 4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CountWords(tt.input)
			if result != tt.expected {
				t.Errorf("CountWords(%q) = %d, want %d", tt.input, result, tt.expected)
			}
		})
	}
}

// Benchmark tests
func BenchmarkCountWords(b *testing.B) {
	// Create a large text for benchmarking
	largeText := strings.Repeat("Go is a programming language that makes it easy to build simple reliable and efficient software ", 1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		CountWords(largeText)
	}
}

func BenchmarkCountWordsSmall(b *testing.B) {
	smallText := "Go is fun"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		CountWords(smallText)
	}
}
