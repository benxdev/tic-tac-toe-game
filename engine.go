// **************************************** FUNCTIONS ARE DEFINED HERE  ****************************************
package main

import (
	"fmt"
	"strings"
)


// print the matrix.
func PrintM(pm Matrix) {
	for _, v := range pm {
		fmt.Printf("%s\n", strings.Join(v, "  "))
	}
	fmt.Println(strings.Repeat(".......", 7))
}


// check for when the play is on the last move.
func IsLastMove(c, mvs int) bool {
	return c == mvs-1
}

// get the playing position and value.
func MPositionAndValue() (string, string) {
	// get the position of placement and value to be placed.
	var playerPosition, playerValue string
	fmt.Print("\nset position and value (e.g: tr <enter> x): \n")
	fmt.Scan(&playerPosition, &playerValue)
	return playerPosition, strings.ToUpper(playerValue)
}

// stores the current playing state of the matrix.
func MStateRecord(ns Matrix) []Matrix {
	newState := ns
	history := Ts.History
	history = append(history, newState)
	return history
}

// collects the recently stores playing state of the matrix.
func MStateRetrieve(h []Matrix) Matrix {
	currentState := h[len(h)-1]
	return currentState
}

// checks the user's input and sends gets coordinate from alignmentMap
func CheckPositionInput(s string) (row, col int) {
	key := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(s, " ", ""), "-", ""))
	if pos, found := AlignmentMap[key]; found {
		return pos[0], pos[1]
	}
	return 0, 0
}
