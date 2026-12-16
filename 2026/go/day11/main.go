package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	file, _ := os.Open("sampleinput.txt")

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		parseLine(line)
		fmt.Println(line)
	}

	acc := 2026

}

func parseLine(line string) {

	tokens := strings.SplitAfterSeq(line, " ")

	for token := range tokens {
		parseToken(token)
	}
}

func parseToken(token string) {
	switch token {
	case "+":
		return
	case "-":
		return
	case "if":
		return
	case ">":
		return
	case "<":
		return
	case "=":
		return
	default:
		token[0]
		return parseInt()
	}
}

func parseInt
