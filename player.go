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

// returns a message that tells the players their player numbers with their names.
func SetPlayerValue(n uint8) string {
	if n == 1 {
		return "X"
	}
	if n == 2 {
		return "O"
	}
	return ""
}

// get the playing position and value.
func GetPositionAndPlayValue() (string, string) {
	// get the position of placement and value to be placed.
	var playerPosition, playerValue string
	fmt.Print("\nset position and value (e.g: tr <enter> x): \n")
	fmt.Scan(&playerPosition, &playerValue)
	return playerPosition, strings.ToUpper(playerValue)
}
