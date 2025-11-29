package main

import (
	"fmt"
	// "bufio"
	"os"
	// "strings"
)

func main() {
	fmt.Print("Enter Player 1 name: ")
	P1, K1 := GetPlayerName()
	fmt.Print("Enter player 2 name: ")
	P2, K2 := GetPlayerName()

	if  P1 == K1 && P1 != K2 {
		Mp := make(map[string]string)
		Mp[K1] = GetPlayerValue(1)
		Mp[K2] = GetPlayerValue(2)
		fmt.Printf("Player 1, %s, has play value of %s.\n", P1, Mp[K1])
		fmt.Printf("Player 2, %s, has play value of %s.\n", P2, Mp[K2])
	} else {
		fmt.Print("Both Player names cannot be equal.")
		os.Exit(0)
	}

	fmt.Println("Default board:")
	PrintM(M)
}
