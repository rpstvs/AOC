package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	file, _ := os.Open("sampleinput.txt")

	scanner := bufio.NewScanner(file)
	acc := 415
	for scanner.Scan() {
		line := scanner.Text()
		acc = parseLine(line, acc)
	}
	fmt.Println(acc)
}

func parseLine(line string, acc int) int {
	//acc = acc + 48 if acc < 460
	tokens := strings.Split(line, " ")
	if strings.Contains(line, "if") {
		comp, _ := strconv.Atoi(tokens[8])
		op := tokens[7]
		if op == "<" && acc < comp {
			//fmt.Println("calculating " + line)
			return CalculateAcc(acc, tokens[2:5])
		} else if op == ">" && acc > comp {
			//fmt.Println("calculating " + line)
			return CalculateAcc(acc, tokens[2:5])
		}
		return acc
	} else {
		//fmt.Println("calculating " + line)
		return CalculateAcc(acc, tokens[2:5])
	}
}

func CalculateAcc(acc int, expr []string) int {
	op := expr[1]
	if expr[0] == "acc" {
		num, _ := strconv.Atoi(expr[2])
		switch op {
		case "+":
			//fmt.Printf("%d + %d\n", acc, num)
			return acc + num
		case "-":
			//fmt.Printf("%d - %d\n", acc, num)
			return acc - num
		}
	}

	if expr[2] == "acc" {
		num, _ := strconv.Atoi(expr[0])
		switch op {
		case "+":
			//fmt.Printf("%d + %d\n", acc, num)
			return num + acc
		case "-":
			//fmt.Printf("%d + %d\n", acc, num)
			return num - acc
		}
	}
	return acc
}
