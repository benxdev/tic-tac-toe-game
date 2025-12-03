// ********** DATA ARE DEFINED HERE **********
package main

type Matrix [][]string

// intialize matrix
var Board = Matrix{
	{"-", "-", "-"},
	{"-", "-", "-"},
	{"-", "-", "-"},
}

type Player struct {
	Name   string
	Number int
	Value  string
	Moves  [][2]int
}

var Player1 = Player{Name: "", Number: 1, Value: "X"}
var Player2 = Player{Name: "", Number: 2, Value: "O"}

var PlayValues []string

// match player position input to built-in coordinate postions
var AlignmentMap = map[string][2]int{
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

var AlignmentIntMap = map[int][2]int{
	1: {0, 0},
	2: {0, 1},
	3: {0, 2},
	4: {1, 0},
	5: {1, 1},
	6: {1, 2},
	7: {2, 0},
	8: {2, 1},
	9: {2, 2},
}
