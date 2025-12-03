package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// GetPlayerName() receives the name of a player,
// returns valid name input as a string.
func GetPlayerName() string {
	scanner := bufio.NewScanner(os.Stdin)
	trials := 2
	for i := range trials {
		if scanner.Scan() {
			name := strings.TrimSpace(scanner.Text())
			if name == "" {
				remaining := trials - i - 1
				if remaining > 0 {
					fmt.Printf("Player name cannot be blank. %d attempt(s) left: \nTry again: ", remaining)
				} else {
					fmt.Println("No attempts left - Game Over!")
					os.Exit(0)
				}
			} else {
				return name
			}
		} else {
			// EOF.
			os.Exit(1)
		}
	}
	// will never run
	return ""
}

// get the playing position and value.
func GetPosition() string {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	pos := scanner.Text()
	return pos
}

// get the playing value.
