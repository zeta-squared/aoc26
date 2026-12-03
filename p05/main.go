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
	forestMap := make([][]string, 0, 100)
	forestMap = append(forestMap, make([]string, 0, 100))
	i := 0

	for {
		r, _, err := buff.ReadRune()
		if err != nil {
			if errors.Is(err, io.EOF) {
				fmt.Println("End of file reached")
			} else {
				fmt.Println(err)
			}
			break
		}

		if r == '\n' {
			i += 1
			forestMap = append(forestMap, make([]string, 0, 100))
			continue
		}

		forestMap[i] = append(forestMap[i], string(r))
	}

	count := 0
	forestMap = forestMap[:len(forestMap)-1]
	for i := range forestMap {
		if i == len(forestMap)-1 {
			break
		}

	outer:
		for j := range forestMap[i] {
			if forestMap[i][j] == "#" {
				for k := i + 1; k < len(forestMap); k++ {
					if forestMap[k][j] == "#" {
						if j+k-i > len(forestMap) - 1 {
							continue outer
						}

						if forestMap[i][j+k-i] == "#" && forestMap[k][j+k-i] == "#" {
							// fmt.Println(i, j)
							// fmt.Println(k, j)
							// fmt.Println(i, k-i)
							// fmt.Println(k, k-i)
							count += 1
						}
					}
				}
			}
		}
	}

	return count;
}
