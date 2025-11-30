// ********** FUNCTIONS ARE DEFINED HERE  **********
package main

import (
	"fmt"
	// "os"
	"strings"
)

// print the matrix.
func PrintM(m Matrix) {
	for _, v := range m {
		fmt.Printf("%s\n\n", strings.Join(v, "    "))
	}
}

// checks the user position input and assigns the coordinates from AlignmentMap
func CheckPositionInput(s string) (row, col int) {
	key := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(s, " ", ""), "-", ""))
	if pos, found := AlignmentMap[key]; found {
		return pos[0], pos[1]
	}
	return 0, 0
}

// check for valid input from player.
func InputIsOk(p, v string) bool {
	_, validP := AlignmentMap[p]
	validV := v == "X" || v == "O"
	return validP && validV
}

// indicate player turns.
func SwitchTurn(v, p1, p2 string) {
	vHis := []string{}
	vHis = append(vHis, v)
	v = vHis[len(vHis)-1]
	if v == "X" {
		fmt.Println("Next Player Turn: ", p2)
	}
	if v == "O" {
		fmt.Println("Next Player Turn: ", p1)
	}
}


// store the current playing state of the matrix.
func MStateRecord(m Matrix) []Matrix {
	newState := m
	history := History
	history = append(history, newState)
	return history
}

// collect the recently stores playing state of the matrix.
func MStateRetrieve(hs []Matrix) Matrix {
	currentState := hs[len(hs)-1]
	return currentState
}

// checks that a player has won by putting their own value in a straight line.
func DetermineWin(m Matrix) (string, bool) {
	// check rows.
	for i := range 3 {
		if m[i][0] != "-" && m[i][0] == m[i][1] && m[i][1] == m[i][2] {
			return m[i][0], true
		}
	}
	// check columns.
	for j := range 3 {
		if m[0][j] != "-" && m[0][j] == m[1][j] && m[1][j] == m[2][j] {
			return m[0][j], true
		}
	}
	// check two diagonals.
	if m[0][0] != "-" && m[0][0] == m[1][1] && m[1][1] == m[2][2] {
		return m[0][0], true
	}
	if m[0][2] != "-" && m[0][2] == m[1][1] && m[1][1] == m[2][0] {
		return m[0][2], true
	}

	return m[-0][-0], false
}
