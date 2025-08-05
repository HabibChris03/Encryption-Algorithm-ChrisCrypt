package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Enter text to encrypt:")
	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error reading input:", err)
		return
	}

	// Trim newline characters
	input = strings.TrimSpace(input)

	encrypted := Encrypt(input)
	fmt.Println("\nEncrypted text:\n", encrypted)


	 decrypted := Decrypt(encrypted)
	fmt.Println("\nDecrypted text:\n", decrypted)
}
