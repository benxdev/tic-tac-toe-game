package main

import (
	"fmt"
	"strings"
)

func main() {
	// display the matrix
	fmt.Print("\noriginal matrix:\n")
	printM(m)
	mPlay()
}


// FUNCTIONS ================================================================================

// mPlay() starts the game and proceeds to call other functions.
func mPlay() {
	moves := 3
	for count := 0; count < moves; count++ {
		row, col := checkPositionInput(mPosition()) // e.g:  0, 1
		playerValue := mValue()
		m[row][col] = playerValue
		state := m // set state as current value of m after modification.

		if isLastMove(count, moves) {
			fmt.Print("\nfinal matrix:\n")
		} else {
			fmt.Print("\ncurrent matrix\n")
		}

		printM(state)
		m = mStateRetrieve(mStateRecord(state)) // matrix value of type Matrix
	}
		
}


// check for when the play is on the last move.
func isLastMove(c, mvs int) bool {
	if (c == mvs - 1) {
		return true
	} 
	return false
}
// print the matrix.
func printM(pm Matrix) {
	for _, v := range pm {
		fmt.Printf("%s\n", strings.Join(v, "  "))
	}
	fmt.Print(strings.Repeat("===", 7))
}
// get the playing position.
func mPosition() string {
	// get the position that the value will be placed in.
	var userPosition string
	fmt.Print("\nset position to play:  ")
	fmt.Scan(&userPosition)
	return userPosition
}
// get the playing value.
func mValue() string {
	fmt.Print("set play value:  ")
	var playerValue string
	fmt.Scan(&playerValue)
	playerValue = strings.ToUpper(playerValue)
	return playerValue
}
// stores the current playing state of the matrix.
func mStateRecord(ns Matrix) []Matrix {
	newState := ns
	history := ts.History
	history = append(history, newState)
	return history
}
// collects the recently stores playing state of the matrix.
func mStateRetrieve(h []Matrix) Matrix {
	currentState := h[len(h)-1]
	return currentState
}
// checks the user's input and sends gets coordinate from alignmentMap
func checkPositionInput(s string) (row, col int) {
	key := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(s, " ", ""), "-", ""))
	if pos, found := alignmentMap[key]; found {
		return pos[0], pos[1]
	}
	return 0, 0
}

 


// DATA TYPES ============================================================================
type Matrix [][]string

// intialize matrix
var m = Matrix{ 
	{"-", "-", "-"},
	{"-", "-", "-"},
	{"-", "-", "-"},
}

type TTT struct {
	History  []Matrix
	GameOver bool
}

var ts = TTT{
	History: []Matrix{},
}


var alignmentMap = map[string][2]int{
	"tl": {0, 0}, "topleft": {0, 0}, "top-left": {0, 0},
	"tm": {0, 1}, "topmiddle": {0, 1},
	"tr": {0, 2}, "topright": {0, 2},
	"ml": {1, 0}, "middleleft": {1, 0},
	"mc": {1, 1}, "middlecenter": {1, 1}, "center": {1, 1}, "c": {1, 1},
	"mr": {1, 2}, "middleright": {1, 2},
	"bl": {2, 0}, "bottomleft": {2, 0},
	"bm": {2, 1}, "bottommiddle": {2, 1},
	"br": {2, 2}, "bottomright": {2, 2},
}

