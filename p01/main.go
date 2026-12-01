package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
)

func main() {
	fileName := os.Args[1]
	result := run(fileName)

	fmt.Println(result)
}

func run(fileName string) int {
	f, err := os.Open(fileName)
	if err != nil {
		fmt.Println(err)
	}

	defer f.Close()
	buff := bufio.NewReader(f)
	idMap := make(map[int]int, 100)
	ids := make([]int, 0, 100)
	for {
		b, err := buff.ReadString('\n')
		if err != nil {
			if errors.Is(err, io.EOF) {
				fmt.Println("End of file reached")
			} else {
				fmt.Println(err)
			}
			break
		}

		bInt, err := strconv.Atoi(b[:len(b)-1])
		if err != nil {
			fmt.Println(err)
			break
		}

		if _, ok := idMap[bInt]; ok {
			idMap[bInt] += 1
		} else {
			idMap[bInt] = 1
			ids = append(ids, bInt)
		}
	}

	slices.SortFunc(ids, func(a, b int) int {
		return idMap[b] - idMap[a]
	})

	return ids[0] * ids[1] * ids[2]
}
