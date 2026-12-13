package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
)

func main() {
	fileName := os.Args[1]

	run(fileName)
}

func run(fileName string) {
	b, err := os.Open(fileName)
	if err != nil {
		log.Fatal(err)
	}

	buff := bufio.NewReader(b)
	mainboard := make([][]string, 0, 100)
	mainboard = append(mainboard, make([]string, 0, 100))
outer:
	for i := 0; i >= 0; i++ {
		for {
			r, _, err := buff.ReadRune()
			if err != nil {
				if errors.Is(err, io.EOF) {
					break outer
				}

				log.Fatal(err)
			}

			if len(mainboard) < i+1 {
				mainboard = append(mainboard, make([]string, 0, 100))
			}

			if r == '\n' {
				break
			}

			mainboard[i] = append(mainboard[i], string(r))
		}
	}

	setCorners(mainboard)
	surroundObstructions(mainboard)
	makeHorizontalConnections(mainboard)

	patchVerticalBoundaries(mainboard)
	makeVerticalConnections(mainboard)

	for _, row := range mainboard {
		fmt.Println(row)
	}
}

func setCorners(mainboard [][]string) {
	rows := len(mainboard) - 1
	columns := len(mainboard[0]) - 1

	if mainboard[0][0] == "." {
		mainboard[0][0] = "F"
	}

	if mainboard[0][columns] == "." {
		mainboard[0][columns] = "7"
	}

	if mainboard[rows][0] == "." {
		mainboard[rows][0] = "L"
	}

	if mainboard[rows][columns] == "." {
		mainboard[rows][columns] = "J"
	}
}

func surroundObstructions(mainboard [][]string) {
	for i, v := range mainboard[0] {
		if v == "#" {
			if i > 0 && mainboard[0][i-1] == "." {
				mainboard[0][i-1] = "7"
			}

			if i < len(mainboard[0]) && mainboard[0][i+1] == "." {
				mainboard[0][i+1] = "F"
			}
		}
	}

	for i, v := range mainboard[len(mainboard)-1] {
		if v == "#" {
			if i > 0 && mainboard[len(mainboard)-1][i-1] == "." {
				mainboard[len(mainboard)-1][i-1] = "J"
			}

			if i < len(mainboard[len(mainboard)-1]) && mainboard[len(mainboard)-1][i+1] == "." {
				mainboard[len(mainboard)-1][i+1] = "L"
			}
		}
	}
}

func makeHorizontalConnections(mainboard [][]string) {
	for i := range mainboard {
		for j, v := range mainboard[i] {
			if v == "." {
				if j != 0 && j != len(mainboard[i])-1 {
					if mainboard[i][j-1] == "F" || mainboard[i][j-1] == "L" {
						if mainboard[i][j+1] == "7" || mainboard[i][j+1] == "J" {
							mainboard[i][j] = "-"
						}
					}
				}
			}
		}
	}
}

func patchVerticalBoundaries(mainboard [][]string) {
	end := len(mainboard[0]) - 1

	for i, v := range mainboard {
		if i != 0 && i != len(mainboard)-1 {
			if v[0] == "." {
					if mainboard[i-1][0] == "F" && mainboard[i+1][0] == "F" {
						mainboard[i][0] = "L"
					} else if mainboard[i-1][0] == "L" && mainboard[i+1][0] == "L" {
						mainboard[i][0] = "F"
					}
			}

			if v[end] == "." {
				if mainboard[i-1][end] == "7" && mainboard[i+1][end] == "7" {
					mainboard[i][end] = "J"
				} else if mainboard[i-1][end] == "J" && mainboard[i+1][end] == "J" {
					mainboard[i][end] = "7"
				}
			}
		}
	}
}

func makeVerticalConnections(mainboard [][]string) {
	cols := len(mainboard[0])
	for i := range cols {
		for j, v := range mainboard {
			if v[i] == "." {
				if j != 0 && j != len(mainboard)-1 {
					if mainboard[j-1][i] == "F" || mainboard[j-1][i] == "7" {
						if mainboard[j+1][i] == "L" || mainboard[j+1][i] == "J" {
							mainboard[j][i] = "|"
						}
					}
				}
			}
		}
	}
}
