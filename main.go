package main

import (
	"fmt"
	"bufio"
	"os"
)

func main() {
	var input = bufio.NewScanner(os.Stdin)
	input.Scan()
	f1 := input.Text()
	fmt.Println("player 1 name: ", f1)
}


















// // display the matrix
// 	fmt.Print("\noriginal matrix:\n")
// 	PrintM(M)
// 	MPlay()


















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

// 		PrintM(state)
// 		M = MStateRetrieve(MStateRecord(state)) // matrix value of type Matrix
// 	}
// }
