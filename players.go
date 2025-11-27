package main 

import (
	"bufio"
	"os"
	"fmt"
)


var scanner =  bufio.NewScanner(os.Stdin)
func GetPlayerName(s *bufio.Scanner, prompt string) string {
    fmt.Print(prompt)
    s.Scan()
    return s.Text()
}
func main() {
	// usage:
	p1Name := GetPlayerName(scanner, "player 1 name: ")
	p2Name := GetPlayerName(scanner, "player 2 name: ")	

	fmt.Print("player 1: ", p1Name, "\n", "player 2: ", p2Name)
}