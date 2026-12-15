package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
)

type Step struct {
	row      int
	col      int
	marker   string
	distance int
}

func main() {
	fileName := os.Args[1]

	fmt.Println(run(fileName))
}

func run(fileName string) int {
	b, err := os.Open(fileName)
	if err != nil {
		log.Fatal(err)
	}

	regions := separateRegions(b)

	product := 1
	for _, region := range regions {
		totalDistance := 0
		for i, v := range region {
			for j, r := range v {
				if r == "@" {
					minDistance := len(region) * (len(region[0]) - 1)
					step := Step{row: i, col: j, marker: string(r), distance: 0}
					traversed := make(map[string]bool)
					stack := initStack(step, traversed, region)
					i := 0
					for {
						if len(stack) == 0 {
							break
						}

						step := stack[len(stack)-1]
						stack = stack[:len(stack)-1]

						if step.marker == "S" {
							minDistance = min(minDistance, step.distance)
							continue
						}

						steps := findSteps(step, traversed, region)
						for _, step := range steps {
							stack = append(stack, step)
						}
						i += 1
					}

					totalDistance += minDistance
				}
			}
		}

		product *= totalDistance
	}

	return product
}

func separateRegions(reader io.Reader) [][][]string {
	buff := bufio.NewReader(reader)
	regions := make([][][]string, 0, 100)
	region := make([][]string, 0, 100)
	for {
		b, err := buff.ReadBytes('\n')
		if err != nil {
			if errors.Is(err, io.EOF) {
				regions = append(regions, region)
				break
			}

			log.Fatal(err)
		}

		b = b[:len(b)-1]

		if string(b) == "" {
			regions = append(regions, region)
			region = make([][]string, 0, 100)
		} else {
			r := make([]string, len(b))
			for i := range b {
				r[i] = string(b[i])
			}

			region = append(region, r)
		}
	}

	return regions
}

func initStack(step Step, traversed map[string]bool, region [][]string) []Step {
	stack := make([]Step, 0, 100)
	steps := findSteps(step, traversed, region)
	for _, step := range steps {
		stack = append(stack, step)
	}

	return stack
}

func findSteps(step Step, traversed map[string]bool, region [][]string) []Step {
	steps := make([]Step, 0, 4)
	if step.row-1 >= 0 && !traversed[fmt.Sprintf("%d,%d", step.row-1, step.col)] {
		if region[step.row-1][step.col] == "." || region[step.row-1][step.col] == "S" {
			steps = append(steps, Step{
				row:      step.row - 1,
				col:      step.col,
				marker:   string(region[step.row-1][step.col]),
				distance: step.distance + 1,
			})
			traversed[fmt.Sprintf("%d,%d", step.row-1, step.col)] = true
		}
	}

	if step.row+1 <= len(region)-1 && !traversed[fmt.Sprintf("%d,%d", step.row+1, step.col)] {
		if region[step.row+1][step.col] == "." || region[step.row+1][step.col] == "S" {
			steps = append(steps, Step{
				row:      step.row + 1,
				col:      step.col,
				marker:   string(region[step.row+1][step.col]),
				distance: step.distance + 1,
			})
			traversed[fmt.Sprintf("%d,%d", step.row+1, step.col)] = true
		}
	}

	if step.col-1 >= 0 && !traversed[fmt.Sprintf("%d,%d", step.row, step.col-1)] {
		if region[step.row][step.col-1] == "." || region[step.row][step.col-1] == "S" {
			steps = append(steps, Step{
				row:      step.row,
				col:      step.col - 1,
				marker:   string(region[step.row][step.col-1]),
				distance: step.distance + 1,
			})
			traversed[fmt.Sprintf("%d,%d", step.row, step.col-1)] = true
		}
	}

	if step.col+1 <= len(region[0])-1 && !traversed[fmt.Sprintf("%d,%d", step.row, step.col+1)] {
		if region[step.row][step.col+1] == "." || region[step.row][step.col+1] == "S" {
			steps = append(steps, Step{
				row:      step.row,
				col:      step.col + 1,
				marker:   string(region[step.row][step.col+1]),
				distance: step.distance + 1,
			})
			traversed[fmt.Sprintf("%d,%d", step.row, step.col+1)] = true
		}
	}

	return steps
}
