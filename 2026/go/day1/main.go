package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	byte, error := os.ReadFile("input.txt")

	if error != nil {
		fmt.Println("error open file")
		return
	}

	numMap := make(map[int]int)
	numArr := make([]item, 0)
	for v := range strings.SplitSeq(string(byte), "\n") {

		num, err := strconv.Atoi(v)
		if err != nil {
		}
		if _, exists := numMap[num]; !exists {
			numMap[num] = 1
		} else {
			numMap[num] += 1
		}
	}
	var f, s, t int
	var k1, k2, k3 int
	for k, v := range numMap {
		numArr = append(numArr)
		if v > f {
			k1 = k
			f = v

		} else if v > s {
			k2 = k
			s = v

		} else if v > t {
			k3 = k
			t = v
		}
	}
	fmt.Printf("%d * %d * %d\n", k1, k2, k3)
	total := k1 * k2 * k3

	fmt.Println(total)
	l1, l2, l3 := least_appearing_ids(numMap)
	total2 := l1 * l2 * l3
	fmt.Printf("%d * %d * %d\n", l1, l2, l3)
	fmt.Println(total2)

	sol2()
}

func least_appearing_ids(numMap map[int]int) (int, int, int) {
	v1 := 99
	v2 := 99
	v3 := 99
	var k1, k2, k3 int
	for k, v := range numMap {
		if k == 0 {
			continue
		}
		if v < v1 {
			k1 = k
			v1 = v

		} else if v < v2 {
			k2 = k
			v2 = v

		} else if v < v3 {
			k3 = k
			v3 = v
		}
	}
	return k1, k2, k3
}
