package main

import "math/rand"

func Encrypt(input string) string {
	var output []rune
	i := 0

	for i < len(input) {
		// Random shift values per cycle
		shift1 := rand.Intn(7) + 18             // 18–24
		shift2 := -1 * (rand.Intn(7) + 8)       // -8 to -14
		shift3 := -1 * (12 - Abs(shift2))       // Based on shift2

		pattern := []int{shift1, shift2, shift3}

		for j := 0; j < 3 && i < len(input); j++ {
			output = append(output, ShiftChar(rune(input[i]), pattern[j]))
			i++
		}

		// Append random char after each cycle
		output = append(output, RandomChar())
	}

	return string(output)
}
