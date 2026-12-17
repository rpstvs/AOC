package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {

	dat, err := os.ReadFile("sampleinput.txt")

	if err != nil {
		return
	}

	grid := createGrid(dat)

	var i, j, squareCounter int
	n := 1

	for j < len(grid)-1 {
		if i > len(grid[j])-1 || grid[j][i] == "\n" {
			i = 0
			j++
		}
		fmt.Println(i, j)
		if grid[j][i] == "#" {
			for j+n < len(grid) && i+n < len(grid[0]) {

				if grid[j+n][i] == "#" && grid[j][i+n] == "#" && grid[j+n][i+n] == "#" {
					squareCounter++
				}

				if i != 0 && i != 5 {
					delta := len(grid[0]) - i
					if grid[delta][i] == "#" && grid[j+i][i+n] == "#" && grid[j+n][n] == "#" {
						squareCounter++
					}
				}
				n++
			}
			n = 1
		}
		i++
	}

	fmt.Println(grid, squareCounter)
}

func createGrid(dat []byte) [][]string {
	lines := strings.Split(string(dat), "\n")

	main_grid := make([][]string, len(lines))

	for i := 0; i < len(main_grid); i++ {
		main_grid[i] = make([]string, len(lines[0]))
	}

	var i, j int
	for _, ch := range dat {
		if ch == '\n' {
			i = 0
			j++
			continue
		}
		main_grid[i][j] = string(ch)
		i++
	}
	return main_grid
}
