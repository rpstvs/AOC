package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func main() {
	file, _ := os.Open("input.txt")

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
			freqMap[item.val] = true
			sum += item.val
		}
	}
	fmt.Println(sum)
	part2(buttons)
}

func part2(buttons []string) {
	queue := []int{0}
	freqMap := map[int]bool{}

	for len(queue) > 0 {
		val := queue[0]
		queue = queue[1:]

		for _, button := range buttons {
			press := calculatePress(button, val)

			if press < 10000 && !freqMap[press] {
				queue = append(queue, press)
				freqMap[press] = true
			}
		}
	}

	sum := 0

	for val, _ := range freqMap {
		sum += val
	}

	fmt.Printf("pt 2 sol: %d", sum)
}

func calculatePress(button string, prevVal int) int {
	op := button[1]
	operation := button[1 : len(button)-1]
	if strings.Contains(operation, "bksp") {
		return prevVal / 10
	}

	if strings.Contains(operation, "oct") {

		return decToOct(prevVal)
	}
	if strings.Contains(operation, "->") {
		nums := strings.Split(operation, "->")
		return replaceNum(nums[0], nums[1], prevVal)
	}
	switch op {
	case '*':
		num, _ := strconv.Atoi(string(button[2 : len(button)-1]))
		return prevVal * num
	case '/':
		if prevVal == 0 {
			return 0
		}
		num, _ := strconv.Atoi(string(button[2 : len(button)-1]))
		return prevVal / num

	default:
		num, _ := strconv.Atoi(string(button[1 : len(button)-1]))
		return prevVal*10 + num
	}

}

func decToOct(num int) int {
	oct := fmt.Sprintf("%o", num)
	res, _ := strconv.Atoi(oct)
	return res
}

func replaceNum(actual string, target string, prevVal int) int {

	s := strconv.Itoa(prevVal)

	new_s := strings.ReplaceAll(s, actual, target)

	num, _ := strconv.Atoi(new_s)
	return num
}
