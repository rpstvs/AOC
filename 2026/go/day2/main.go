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
	file, err := os.Open("sampleinput.txt")

	if err != nil {
		return
	}

	data, err := io.ReadAll(file)

	if err != nil {
		return
	}

	waypointBasic := []byte{'r', 'o', 'y', 'g', 'b', 'v'}
	arrangedData := arrangeData(data)

	fastPointer := 02
	index := 0
	steps := 0
	for {
		if index == len(arrangedData) {
			break
		}
		if fastPointer == len(waypointBasic) {
			fastPointer = 0
			steps++
			continue
		}
		if waypointBasic[fastPointer] == arrangedData[index] {
			index++
			fastPointer++
		} else {
			fastPointer++
		}
		steps++
	}

	fmt.Println(steps)

}

/*
cant add I it needs to be the delta between the last position we were.
maybe 2 pointers
*/

func arrangeData(dat []byte) []byte {
	waypointBasic := []byte{'r', 'o', 'y', 'g', 'b', 'v'}
	slowPointer := 0
	fastPointer := 0
	index := 0

	for index < len(waypointBasic) {
		if fastPointer == len(dat) {
			index++
			fastPointer = slowPointer
			continue
		}
		if waypointBasic[index] == dat[fastPointer] {
			dat[slowPointer], dat[fastPointer] = dat[fastPointer], dat[slowPointer]
			slowPointer++
		}
		fastPointer++
	}
	fmt.Println(string(dat))
	return dat
}
