package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// GetPlayerName() receives the name of a player,
// returns valid name input as a string.
func GetPlayerName() (string, string) {
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		fmt.Println("\nGame Over.")
		os.Exit(0)
	}
    input := strings.TrimSpace(scanner.Text())
	if input == "" {
		fmt.Println("Invalid Input - Game Over")
		os.Exit(0)
	}
	return input, input
}

// AllocatePlayerByname() receives the name of a player from GetPlayerName and a predefined player number,
// returns a message that tells the players their player numbers with their names.
func GetPlayerValue(n uint8) string {
    if n == 1 {
       return "X"
    } 
	if n == 2 {
		return "O"
	}
	return ""
}

// func GetPlayerPosition(s *bufio.scanner, prompt string) string {
// 	fmt.Print(prompt)
// 	s.Scan()
// 	return s.Text()
// }
