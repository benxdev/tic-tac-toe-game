// ********** FUNCTIONS ARE DEFINED HERE  **********
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ********** GAMEPLAY FUNCTIONS **********

// print the matrix.
func PrintM(m Matrix) {
	for _, v := range m {
		fmt.Printf("%s\n\n", strings.Join(v, "    "))
	}
}

// checks the user position input and assigns the coordinates from AlignmentMap
func ParsePosition(s string) (row, col int) {
	key := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(s, " ", ""), "-", ""))
	if pos, found := AlignmentMap[key]; found {
		return pos[0], pos[1]
	}
	intKey, _ := strconv.Atoi(s)
	if intPos, found := AlignmentIntMap[intKey]; found {
		return intPos[0], intPos[1]
	}
	return 0, 0
}

func InputIsOk(p string) bool {
	_, validP := AlignmentMap[p]
	intKey, _ := strconv.Atoi(p)
	_, validIntP := AlignmentIntMap[intKey]
	return validP || validIntP
}

func MStateRecord(m Matrix) []Matrix {
	newState := m
	var history = []Matrix{}
	history = append(history, newState)
	return history
}
func MStateRetrieve(hs []Matrix) Matrix {
	currentState := hs[len(hs)-1]
	return currentState
}
func DetermineWin(m Matrix) (string, bool) {
	// rows.
	for i := range 3 {
		if m[i][0] != "-" && m[i][0] == m[i][1] && m[i][1] == m[i][2] {
			return m[i][0], true
		}
	}
	// columns.
	for j := range 3 {
		if m[0][j] != "-" && m[0][j] == m[1][j] && m[1][j] == m[2][j] {
			return m[0][j], true
		}
	}
	// diagonals.
	if m[0][0] != "-" && m[0][0] == m[1][1] && m[1][1] == m[2][2] {
		return m[0][0], true
	}
	if m[0][2] != "-" && m[0][2] == m[1][1] && m[1][1] == m[2][0] {
		return m[0][2], true
	}

	return m[-0][-0], false
}

func BoardIsFull(m Matrix) bool {
    for _, row := range m {
        for _, cell := range row {
            if cell == "-" { // or whatever you use for empty: " ", "-"
                return false
            }
        }
    }
    return true
}



// ********** PLAYER INPUT **********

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
