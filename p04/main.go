package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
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
	// waypoints := make([]rune, 0, 6)
	// optimisedPath := make([]rune, 0, 100)
	coord := map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}
	metric := [][]int{
		{6, 1, 2, 3, 4, 5},
		{5, 6, 1, 2, 3, 4},
		{4, 5, 6, 1, 2, 3},
		{3, 4, 5, 6, 1, 2},
		{2, 3, 4, 5, 6, 1},
		{1, 2, 3, 4, 5, 6},
	}
	waypointMap := make(map[rune]int)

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

		waypointMap[b] +=1
	}

	waypoints := slices.Collect(maps.Keys(waypointMap))
	sortedWaypoints := make([]rune, len(waypointMap))
	for i := range sortedWaypoints {
		j := 0
		currentDistance := 0
		for k, v := range waypoints {
			distance := metric[coord[current]][coord[v]]
			if (distance > currentDistance) {
				sortedWaypoints[i] = v
				currentDistance = distance
				j = k
			}
		}

		current = sortedWaypoints[i]
		waypoints = slices.Delete(waypoints, j, j+1)
	}

	current = 'r'
	for _, k := range sortedWaypoints {
		v := waypointMap[k]
		if v > 1 {
			distance += (v-1) * metric[coord[k]][coord[k]]
		}

		distance += metric[coord[current]][coord[k]]
		current = k
	}

	return distance
}
