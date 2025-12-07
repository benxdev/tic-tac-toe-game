package main

import (
	"fmt"
	"os"
)

func main() {
	// Player names in:
	fmt.Print("Enter Player 1 name: ")
	Player1.Name = GetPlayerName()
	fmt.Print("Enter player 2 name: ")
	Player2.Name = GetPlayerName()

	if Player1.Name != Player2.Name {
		fmt.Printf("%s is %s.\n%s is %s.\n", Player1.Name, Player1.Value, Player2.Name, Player2.Value)
	} else {
		fmt.Print("Both Player names cannot be equal.")
		os.Exit(0)
	}

	fmt.Print("\nPlaying board:\n")
	PrintM(Board)
	fmt.Printf("\n%s, player %d to start,\n", Player1.Name, Player1.Number)

	// ********** PROCEED TO GAMEPLAY  **********
	current := Player1
		moves := 1

	for {
		v, won := DetermineWin(Board)
		if !won {
			
			// receive player position.
			fmt.Printf("%s (%s), enter position (1-9): ", current.Name, current.Value)
			pos := GetPosition()

			if !InputIsOk(pos) {
				fmt.Println("Invalid input! Please enter a number between 1 and 9.")
				continue
			}

			row, col := ParsePosition(pos)

			// Check if position is already taken
			if Board[row][col] != "-" {
				fmt.Println("Position is taken. Choose a different one.")
				continue
			}

			// Valid empty position → place the mark
			Board[row][col] = current.Value
			moves = moves + 1
			//change this
			if moves == 9 && won {
				fmt.Print("\nFinal board result:\n")
				PrintM(Board)
				fmt.Println("It's a draw!")
				fmt.Println("\nPress Enter to close...")
				fmt.Scanln()
				os.Exit(0)
			}

			state := Board // set state as current value of M after modification.
			
			if !won {
				fmt.Print("Current board:\n")
				PrintM(state)

				// switch players
				if current.Name == Player1.Name {
					current = Player2
				} else {
					current = Player1
				}

				// update Board:
				history := MStateRecord(state)
				Board = MStateRetrieve(history)
			}
		} else {
			fmt.Print("\nFinal board result:\n")
			PrintM(Board)
			switch v {
			case Player1.Value:
				fmt.Println(Player1.Name, "Wins!")
			case Player2.Value:
				fmt.Println(Player2.Name, "Wins!")
			}
			fmt.Println("\nPress Enter to close...")
			fmt.Scanln()
			os.Exit(0)
		}
		
	}
}
