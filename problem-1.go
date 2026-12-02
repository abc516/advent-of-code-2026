package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	// "maps"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func main() {
	mp := make(map[int]int)

	fPath := filepath.Join(".", "problem-1-input.txt")

	fBytes, err := os.ReadFile(fPath)
	check(err)

	f, err := os.Open(fPath)

	fsmall := make([]byte, 3)

	byteOffset := 0

	for numBytesRead := 0; byteOffset < len(fBytes); byteOffset += numBytesRead + 1 {
		numBytesRead, err = f.ReadAt(fsmall, int64(byteOffset))

		if err != nil {
			break
		}
		strNum := string(fsmall)
		iNum := 0
		iNum, err = strconv.Atoi(strNum)
		mp[iNum]++
	}

	maxVal := 0
	maxKey := -1
	keys := make([]int, 0, len(mp))
	for k := range mp {
		keys = append(keys, k)
	}
	for i := 0; i < len(mp); i++ {
		currKey := keys[i]
		currVal := mp[currKey]
		if currVal > maxVal {
			maxVal = currVal
			maxKey = currKey
		}

	}

	secondMax := 0
	secKey := -1

	for i := 0; i < len(mp); i++ {
		currKey := keys[i]
		currVal := mp[currKey]
		if currVal > secondMax && currVal <= maxVal && currKey != maxKey {
			secondMax = currVal
			secKey = currKey
		}

	}

	thirdMax := 0
	thirdKey := -1

	for i := 0; i < len(mp); i++ {
		currKey := keys[i]
		currVal := mp[currKey]
		if currVal > thirdMax && currVal <= secondMax && currKey != maxKey && currKey != secKey {
			thirdMax = currVal
			thirdKey = currKey
		}

	}

	fmt.Println("solution")
	fmt.Println(maxKey * secKey * thirdKey)

	lowestVal := 4000
	lowestKey := -1

	for i := 0; i < len(mp); i++ {
		currKey := keys[i]
		currVal := mp[currKey]
		if currVal < lowestVal {
			lowestVal = currVal
			lowestKey = currKey
		}
	}
	secLowestVal := 4000
	secLowestKey := -1

	for i := 0; i < len(mp); i++ {
		currKey := keys[i]
		currVal := mp[currKey]
		if currVal < secLowestVal && currVal >= lowestVal && lowestKey != currKey {
			secLowestVal = currVal
			secLowestKey = currKey
		}
	}
	thirdLowestVal := 4000
	thirdLowestKey := -1

	for i := 0; i < len(mp); i++ {
		currKey := keys[i]
		currVal := mp[currKey]
		if currVal < thirdLowestVal && currVal >= secLowestVal && lowestKey != currKey && secLowestKey != currKey {
			thirdLowestVal = currVal
			thirdLowestKey = currKey
		}
	}

	fmt.Println("2nd solution")
	fmt.Println(lowestKey * secLowestKey * thirdLowestKey)
}
