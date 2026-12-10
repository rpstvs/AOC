package main

import (
	"fmt"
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

	freqMap := make(map[int]bool)
	sum := 0
	for _, item := range queue {
		if _, exists := freqMap[item.val]; !exists {
			sum += item.val
		}
	}
	fmt.Println(sum)
}

func calculatePress(button string, prevVal int) int {
	op := button[1]
	switch op {
	case '*':
		num, _ := strconv.Atoi(string(button[1 : len(button)-1]))
		return prevVal * num
	case '/':
		num, _ := strconv.Atoi(string(button[1 : len(button)-1]))
		return prevVal / num

	default:
		num, _ := strconv.Atoi(string(button[1 : len(button)-1]))
		return prevVal*10 + num
	}

	if strings.Contains(button, "bksp") {
		return prevVal % 10
	}

	if strings.Contains(button, "oct") {
		return 1
	}
	if strings.Contains(button, "oct") {
		return 1
	}
	if strings.Contains(button, "->") {
		return 1
	}
	return 0
}

func decToOct(num int) int {
	i := 0
	res := 0
	for num > 0 {
		overflow := 0
		remainder := num % 10
		remainder += overflow
		if remainder > 7 {
			overflow = 1
			remainder = 0
		}
		res += remainder*8 ^ i
	}
	return res
}
