package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
)

func main() {
	fileName := os.Args[1]
	distance := run(fileName)

	fmt.Println(distance)
}

func run(fileName string) int {
	f, err := os.Open(fileName)
	if err != nil {
		fmt.Println(err)
	}

	defer f.Close()
	buff := bufio.NewReader(f)

	current := 'r'
	distance := 0
	coord := map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}
	metric := [][]int{
		{6, 1, 2, 3, 4, 5},
		{5, 6, 1, 2, 3, 4},
		{4, 5, 6, 1, 2, 3},
		{3, 4, 5, 6, 1, 2},
		{2, 3, 4, 5, 6, 1},
		{1, 2, 3, 4, 5, 6},
	}

	for {
		b, _, err := buff.ReadRune()
		if err != nil {
			if errors.Is(err, io.EOF) {
				fmt.Println("End of file reached")
			} else {
				fmt.Println(err)
			}
			break
		}

		if b == '\n' {
			break
		}

		distance += metric[coord[current]][coord[b]]
		current = b
	}

	return distance
}
