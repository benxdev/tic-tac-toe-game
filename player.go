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
	trials := 2

	for i := range trials {
		if scanner.Scan() {
			input := strings.TrimSpace(scanner.Text())
			if input == "" {
				remaining := trials - i - 1
				if remaining > 0 {
					fmt.Printf("Player name cannot be blank. %d attempt(s) left: \nTry again: ", remaining)
				} else {
					fmt.Println("No attempts left - Game Over!")
					os.Exit(0)
				}
			} else {
				return input, input
			}
		} else {
			// EOF.
			os.Exit(1)
		}
	}
	// will never run
	return "", ""
}

// get the playing position and value.
func GetPositionAndPlayValue() (string, string) {
	fmt.Print("set position and value (e.g: tr <enter> x): \n")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	playerPosition := scanner.Text()
	scanner.Scan()
	playerValue := scanner.Text()
	return playerPosition, strings.ToUpper(playerValue)
}