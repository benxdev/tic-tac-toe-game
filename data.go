// ********** DATA ARE DEFINED HERE **********
package main

type Matrix [][]string

// slice to store the current new state of the matrix after alteration
var History = []Matrix{}

// var ValueHistory = []string{}

// intialize matrix
var M = Matrix{
	{"-", "-", "-"},
	{"-", "-", "-"},
	{"-", "-", "-"},
}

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
