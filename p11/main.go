package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"slices"
	"strings"
)

func main() {
	fileName := os.Args[1]

	result := run(fileName)

	fmt.Println(result)
}

func run(fileName string) string {
	f, err := os.Open(fileName)
	if err != nil {
		fmt.Println(err)
	}

	defer f.Close()
	buff := bufio.NewReader(f)
	lights := make(map[string][]string)
	for {
		s, err := buff.ReadString('\n')
		if err != nil {
			if errors.Is(err, io.EOF) {
				fmt.Println("End of file reached")
			} else {
				log.Fatal(err)
			}
			break
		}

		lightIds := strings.Split(s[:len(s)-1], "-")
		source := lightIds[0]
		targets := strings.Split(lightIds[1], ",")
		lights[source] = append(lights[source], targets...)

		for _, v := range targets {
			lights[v] = append(lights[v], source)
		}
	}

	for {
		boundary, newGrid := removeBoundary(lights)
		for k := range boundary {
			if len(boundary[k]) == 3 {
				for _, v := range boundary[k] {
					if _, ok := newGrid[v]; ok {
						newGrid[v] = slices.DeleteFunc(newGrid[v], func(l string) bool {
							return l == k
						})
					}
				}
			}
		}

		lights = newGrid
		if len(lights) == 1 {
			for k := range lights {
				return k
			}
		}
	}
}

func removeBoundary(grid map[string][]string) (map[string][]string, map[string][]string) {
	boundary := make(map[string][]string)
	newGrid := make(map[string][]string)
	for k := range grid {
		if len(grid[k]) == 4 {
			newGrid[k] = grid[k]
		} else {
			boundary[k] = grid[k]
		}
	}

	return boundary, newGrid
}
