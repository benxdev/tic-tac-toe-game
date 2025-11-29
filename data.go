// **************************************** DATA ARE DEFINED HERE ****************************************
package main


type Matrix [3][3]string

// intialize matrix
var M = Matrix{
	{"-", "-", "-"},
	{"-", "-", "-"},
	{"-", "-", "-"},
}

type TTT struct {
	History  []Matrix
	GameOver bool
}

var Ts = TTT{
	History: []Matrix{},
}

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

var Wins = [8][3][2]string{
        // rows
          {{{0,0}, {0,1}, {0,2}}, {{1,0}, {1,1}, {1,2}}, {{2,0}, {2,1}, {2,2}}},
        // columns
        {{{0,0}, {1,0}, {2,0}}, {{0,1}, {1,1}, {2,1}}, {{0,2}, {1,2}, {2,2}}},
        // diagonals
        {{{0,0}, {1,1}, {2,2}}, {{0,2}, {1,1}, {2,0}}},
    }	