package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Print("Enter Player 1 name: ")
	P1, K1 := GetPlayerName()
	fmt.Print("Enter player 2 name: ")
	P2, K2 := GetPlayerName()

	// set player value ownership
	Mp := make(map[string]string)
	Mp[K1] = "X"
	Mp[K2] = "O"

	// Set player names and value
	if P1 == K1 && P1 != K2 {
		fmt.Printf("%s(1) has play value of %s.\n", P1, Mp[K1])
		fmt.Printf("%s(2) has play value of %s.\n", P2, Mp[K2])
	} else {
		fmt.Print("Both Player names cannot be equal.")
		os.Exit(0)
	}

	fmt.Print("\nPlaying board:\n")
	PrintM(Board)
	fmt.Printf("\n%s(1) to start,\n", P1)

	// ********** PROCEED TO GAMEPLAY  **********

	for {
		v, won := DetermineWin(Board)
		if !won {
			// receive player position and value
			pos, val := GetPositionAndPlayValue()

			// end game here if user value input is not a valid position or value of X or O.
			if !InputIsOk(pos, val) {
				fmt.Print("Invalid Input - Game Over!")
				os.Exit(0)
			}

			// proceed
			row, col := CheckPositionInput(pos) // e.g:  0, 1
			Board[row][col] = val
			state := Board // set state as current value of M after modification.

			if !won {
				fmt.Print("Current board:\n")
				PrintM(state)
				if val == "X" {
					fmt.Println("Next Player Turn: ", P2)
				}
				if val == "O" {
					fmt.Println("Next Player Turn: ", P1)
				}
			}

			// update Board:
			history := MStateRecord(state)
			Board = MStateRetrieve(history)

		} else {
				fmt.Print("\nFinal board result:\n")
				PrintM(Board)
				switch v {
				case Mp[K1]:
					fmt.Println(P1, "Wins!")
				case Mp[K2]:
					fmt.Println(P2, "Wins!")
				}
				os.Exit(0)
			}

	}
}
