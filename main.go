package main

import (
	"fmt"
)

func main() {
	// display the matrix
	fmt.Print("\noriginal matrix:\n")
	PrintM(M)
	MPlay()
}

// MPlay() starts the game and proceeds to call other functions.
func MPlay() {
	
}







































// func MPlay() {
// 	moves := 3
// 	for count := 0; count < moves; count++ {
// 		playerPosition, playerValue := MPositionAndValue()
// 		row, col := CheckPositionInput(playerPosition) // e.g:  0, 1
// 		M[row][col] = playerValue
// 		state := M // set state as current value of m after modification.

// 		if IsLastMove(count, moves) {
// 			fmt.Print("\nfinal matrix:\n")
// 		} else {
// 			fmt.Print("\ncurrent matrix:\n")
// 		}

// 		printM(state)
// 		M = MStateRetrieve(MStateRecord(state)) // matrix value of type Matrix
// 	}
// }
