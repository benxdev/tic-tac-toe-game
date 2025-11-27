package main

import (
	"bufio"
	"fmt"
)

func GetPlayerName(s *bufio.Scanner, prompt string) string {
	fmt.Print(prompt)
	s.Scan()
	return s.Text()
}

func GetPlayerValue(s *bufio.Scanner, prompt string) string {
	fmt.Print(prompt)
	s.Scan()
	return s.Text()
}

func GetPlayerPosition(s *bufio.Scanner, prompt string) string {
	fmt.Print(prompt)
	s.Scan()
	return s.Text()
}

