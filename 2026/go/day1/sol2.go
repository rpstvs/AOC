package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type item struct {
	id   int
	freq int
}

func sol2() {
	byte, error := os.ReadFile("sampleinput.txt")

	if error != nil {
		fmt.Println("error open file")
		return
	}

	numMap := make(map[int]item)
	numArr := make([]item, 0)
	for v := range strings.SplitSeq(string(byte), "\n") {

		num, err := strconv.Atoi(v)
		if err != nil {
		}
		if _, exists := numMap[num]; !exists {
			numMap[num] = item{
				id:   num,
				freq: 1,
			}
		} else {
			count := numMap[num]
			numMap[num] = item{
				id:   num,
				freq: count.freq + 1,
			}
		}
	}

	for _, v := range numMap {
		numArr = append(numArr, v)
	}
	fmt.Println(numArr)
	quicksort(numArr, 0, len(numArr)-1)
	fmt.Println("after")
	fmt.Println(numArr)

}

func partition(arr []item, low, high int) int {
	i := low - 1
	pivot := arr[high].freq
	for j := low; j < high; j++ {
		if arr[j].freq <= pivot {
			i++
			arr[i], arr[j] = arr[j], arr[i]
		}
	}
	arr[i+1], arr[pivot] = arr[pivot], arr[i+1]
	return i + 1
}

func quicksort(arr []item, low, high int) {
	if low < high {
		pivot := partition(arr, low, high)

		quicksort(arr, low, pivot-1)
		quicksort(arr, pivot+1, high)
	}
}
