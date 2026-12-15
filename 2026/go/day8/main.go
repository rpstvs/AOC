package main

import (
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

func main() {
	file, err := os.Open("sampleinput.txt")

	if err != nil {
		return
	}

	dat, _ := io.ReadAll(file)

	inputs := strings.Split(string(dat), "\n")

	seed := strings.Split(inputs[0], ": ")[1]
	passwordStart, _ := strconv.Atoi(strings.Split(inputs[1], ": ")[1])
	passwordLength, _ := strconv.Atoi(strings.Split(inputs[2], ": ")[1])

	extendedSeed := buildextendedSeed(seed, passwordLength+100+passwordStart)
	fmt.Println(extendedSeed[passwordStart-1 : passwordStart+passwordLength-1])

	pt2 := ""

	for i := range passwordLength {
		pt2 = pt2 + charAt(seed, 100000000000000+passwordStart+i)
	}
	fmt.Println(pt2)
}

func buildextendedSeed(seed string, length int) string {

	i := 0
	j := 1
	var sb strings.Builder
	sb.WriteString(seed)

	for len(seed) < length+2 {
		substr := seed[i:j]

		for k := len(substr) - 1; k >= 0; k-- {
			sb.WriteByte(substr[k])
			seed = seed + string(substr[k])
			//fmt.Println(seed)
		}
		i += 1
		j = i*2 + 1
	}

	return sb.String()
}

func charAt(seed string, pos int) string {
	ls := len(seed)

	for pos > ls {
		t := pos - ls
		tmp := int(math.Sqrt(float64(8*t+1) - 1))
		n := tmp / 2
		if (n*(n+1))/2 < t {
			n += 1
		}
		k := t - (n*(n-1))/2
		pos = 2*n - k
	}
	return string(seed[pos-1])
}
