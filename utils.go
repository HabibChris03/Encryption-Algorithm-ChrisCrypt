package main

import (
	"math/rand"
	"time"
)

const (
	minASCII = 32
	maxASCII = 126
)

func init() {
	// Seed the random generator once
	rand.Seed(time.Now().UnixNano())
}

// ShiftChar shifts a rune forward or backward, wrapping within printable ASCII
func ShiftChar(r rune, shift int) rune {
	rangeSize := maxASCII - minASCII + 1
	shifted := ((int(r)-minASCII+shift)%rangeSize + rangeSize) % rangeSize
	return rune(minASCII + shifted)
}

// RandomChar returns a random printable ASCII character
func RandomChar() rune {
	return rune(rand.Intn(maxASCII-minASCII+1) + minASCII)
}

// Abs returns the absolute value of an integer
func Abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
