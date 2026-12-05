package main

import (
	"fmt"
	"io"
	"os"
)

/*
roygbvroygbv
01234567891011
*/
func main() {
	file, err := os.Open("input.txt")

	if err != nil {
		return
	}

	data, err := io.ReadAll(file)

	if err != nil {
		return
	}

	waypointMap := map[byte]int{
		'r': 1,
		'o': 2,
		'y': 3,
		'g': 4,
		'b': 5,
		'v': 6,
	}
	arrangedData := arrangeData(data)

	index := 0
	steps := 0
	for {
		if index+1 == len(arrangedData) {
			break
		}

		if arrangedData[index+1] == arrangedData[index] {
			steps += 6
			fmt.Printf("adding %d: start: %c, end: %c \n", 6, arrangedData[index], arrangedData[index+1])
		} else {
			dist := waypointMap[arrangedData[index+1]] - waypointMap[arrangedData[index]]

			if dist < 0 {
				dist += 6
			}
			fmt.Printf("adding %d: start: %c, end: %c \n", dist, arrangedData[index], arrangedData[index+1])
			steps += dist
		}
		index++
	}

	fmt.Println(steps + 6)

}

func arrangeData(dat []byte) []byte {
	waypointBasic := []byte{'r', 'o', 'y', 'g', 'b', 'v'}
	freq := make(map[byte]any)
	slowPointer := 0
	fastPointer := 0
	index := 0
	curr := byte('r')

	for _, ch := range dat {
		if _, exists := freq[ch]; !exists {
			freq[ch] = true
		}
	}

	for index < len(waypointBasic) {
		if fastPointer == len(dat) {
			index++
			fastPointer = slowPointer
			delete(freq, curr)
			curr = calculateMaxDistChar(curr, freq)
			continue
		}
		if curr == dat[fastPointer] {
			dat[slowPointer], dat[fastPointer] = dat[fastPointer], dat[slowPointer]
			slowPointer++
		}
		fastPointer++
	}
	fmt.Println(string(dat))
	return dat
}

/*
The data needs to be re arranged... to maximize distance
*/

func calculateMaxDistChar(curr byte, availableWay map[byte]any) byte {
	waypointMap := map[byte]int{
		'r': 1,
		'o': 2,
		'y': 3,
		'g': 4,
		'b': 5,
		'v': 6,
	}

	var maxDist int
	var res byte

	for k, _ := range availableWay {
		dist := waypointMap[k] - waypointMap[curr]

		if dist <= 0 {
			dist += 6
		}

		if dist >= maxDist {
			maxDist = dist
			res = k
		}
	}
	return res
}
