package main

import (
	"io"
	"os"
	"strconv"
	"strings"
)

func main() {
	file, _ := os.Open("sampleinput.txt")

	dat, _ := io.ReadAll(file)

	buttons := strings.Split(string(dat), " ")

	type state struct {
		presses int
		val     int
	}

	queue := []state{{0, 0}}

	for i := 0; i < 3; i++ {
		newQueue := []state{}
		for _, item := range queue {
			for _, button := range buttons {
				newQueue = append(newQueue, state{item.presses + 1, calculatePress(button, item.val)})
			}
		}
		queue = newQueue
	}
}

func calculatePress(button string, prevVal int) int {
	op := button[1 : len(button)-1]
	switch op {
	case op == '*':
		num, _ := strconv.Atoi(string(button[1 : len(button)-1]))
		return prevVal * num
	case button[1] == '/':
		num, _ := strconv.Atoi(string(button[2]))
		return prevVal / num
	case strings.Contains(button, "bksp"):
		return prevVal % 10
	case strings.Contains(button, "oct"):

		return
	default:
		num, _ := strconv.Atoi(string(button[2]))
		return prevVal*10 + num
	}
}
