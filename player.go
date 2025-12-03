package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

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
	// never run
	return ""
}

func GetPosition() string {
	scanner := bufio.NewScanner(os.Stdin)
	trials := 2
	for i := range trials {
		if scanner.Scan() {
			pos := strings.TrimSpace(scanner.Text())
			if pos == "" {
				remaining := trials - i - 1
				if remaining > 0 {
					fmt.Printf("Invalid position. %d attempt(s) left: \nTry again: ", remaining)
				} else {
					fmt.Println("No attempts left - Game Over!")
					os.Exit(0)
				}
			} else {
				return pos
			}
		} else {
			// EOF.
			os.Exit(1)
		}
	}
	// never run.
	return ""
}
