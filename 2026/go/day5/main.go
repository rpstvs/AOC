package main

import (
	"io"
	"os"
	"strings"
)

func main() {
	file, _ := os.Open("sampleinput.txt")

	dat, _ := io.ReadAll(file)

	buttons := strings.Split(string(dat), " ")

	queue := []string{}

	for i < len(commands) {
		comb = append(comb, commands[i])
	}
}
