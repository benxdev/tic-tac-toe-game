package main

import (
	"fmt"
	"os"
)

func main() {
	PlayValues = append(PlayValues, Player1.Value, Player2.Value)

	// Player names in:
	fmt.Print("Enter Player 1 name: ")
	Player1.Name = GetPlayerName()
	fmt.Print("Enter player 2 name: ")
	Player2.Name = GetPlayerName()

	if Player1.Name != Player2.Name {
		fmt.Printf("%s has play value of %s.\n", Player1.Name, Player1.Value)
		fmt.Printf("%s has play value of %s.\n", Player2.Name, Player2.Value)
	} else {
		fmt.Print("Both Player names cannot be equal.")
		os.Exit(0)
	}

	fmt.Print("\nPlaying board:\n")
	PrintM(Board)
	fmt.Printf("\n%s, player %d to start,\n", Player1.Name, Player1.Number)

	// ********** PROCEED TO GAMEPLAY  **********
	current := Player1

	for {
		v, won := DetermineWin(Board)
		if !won {
			// receive player position.
			pos := GetPosition()

			// define val
			val := current.Value

			// proceed
			row, col := CheckPositionInput(pos) // e.g:  0, 1

			Board[row][col] = val
			state := Board // set state as current value of M after modification.

			if !won {
				fmt.Print("Current board:\n")
				PrintM(state)

				switch val {
				case Player1.Value:
					fmt.Println("Next Player Turn: ", Player2.Name)
				case Player2.Value:
					fmt.Println("Next Player Turn: ", Player1.Name)
				}

				// switch players
				if current.Name == Player1.Name {
					current = Player2
				} else {
					current = Player1
				}

				// update Board:
				history := MStateRecord(state)
				Board = MStateRetrieve(history)
			} else {
				fmt.Print("\nFinal board result:\n")
				PrintM(Board)
				switch v {
				case Player1.Value:
					fmt.Println(Player1.Name, "Wins!")
				case Player2.Value:
					fmt.Println(Player2.Name, "Wins!")
				}
				os.Exit(0)
			}

		}

	}
}

// // end game here if user value input is not a valid position or value of X or O.
// if !InputIsOk(pos, val) {
// 	fmt.Print("Invalid Input - Game Over!")
// 	os.Exit(0)
// }
