package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func main() {
	fileName := os.Args[1]

	x, y := run(fileName)

	fmt.Println(x, y)
}

func run(fileName string) (int, int) {
	b, err := os.Open(fileName)
	if err != nil {
		log.Fatal(err)
	}

	buff := bufio.NewReader(b)
	instructions := make([]string, 0, 1000)
	markers := make([]string, 2)
	var m1, m2 *regexp.Regexp
	for {
		s, err := buff.ReadString('\n')
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}

			log.Fatal(err)
		}

		instruction := s[:len(s)-1]

		if strings.Contains(instruction, "SHOVEL") {
			splitInstruction := strings.Split(instruction, " and ")
			locations := strings.Split(splitInstruction[0], " ")
			markers[0] = locations[len(locations)-1]
			markers[1] = splitInstruction[1]

			m1 = markerRe(markers[0])
			m2 = markerRe(markers[1])
		} else {
			instructions = append(instructions, instruction)
		}
	}

	m1Queue := make([]string, 0, len(instructions))
	m2Queue := make([]string, 0, len(instructions))
	for _, instruction := range instructions {
		if m1.MatchString(instruction) {
			m1Queue = append(m1Queue, instruction)
		}

		if m2.MatchString(instruction) {
			m2Queue = append(m2Queue, instruction)
		}
	}

	atRe := markerRe("at")
	fromRe := markerRe("from")
	betweenRe := markerRe("between")
	coords := make(map[string][]int)
	for {
		if len(m1Queue) == 0 {
			break
		}

		instruction := m1Queue[0]
		m1Queue = m1Queue[1:]
		fmt.Println(instruction)
		if atRe.MatchString(instruction) {
			marker, coord := parseAt(instruction)
			coords[marker] = coord
			continue
		} else if fromRe.MatchString(instruction) {
			t, f, offset := parseFrom(instruction)
			if coord, ok := coords[f]; ok {
				x := coord[0] + offset[0]
				y := coord[1] + offset[1]
				coords[t] = []int{x, y}
				continue
			}

			matched, newInstructions := fetchInstructionFor(f, instructions)
			instructions = newInstructions
			m1Queue = append(m1Queue, matched...)
		} else if betweenRe.MatchString(instruction) {
			marker, b := parseBetween(instruction)
			coord1, ok1 := coords[b[0]]
			coord2, ok2 := coords[b[1]]
			if ok1 && ok2 {
				x := (coord1[0] + coord2[0]) / 2
				y := (coord1[1] + coord2[1]) / 2
				coords[marker] = []int{x, y}
				continue
			}

			for _, v := range b {
				matched, newInstructions := fetchInstructionFor(v, instructions)
				instructions = newInstructions
				m1Queue = append(m1Queue, matched...)
			}
		}

		m1Queue = append(m1Queue, instruction)
	}

	for {
		if len(m2Queue) == 0 {
			break
		}

		instruction := m2Queue[0]
		m2Queue = m2Queue[1:]
		if atRe.MatchString(instruction) {
			marker, coord := parseAt(instruction)
			coords[marker] = coord
			continue
		} else if fromRe.MatchString(instruction) {
			t, f, offset := parseFrom(instruction)
			if coord, ok := coords[f]; ok {
				x := coord[0] + offset[0]
				y := coord[1] + offset[1]
				coords[t] = []int{x, y}
				continue
			}

			matched, newInstructions := fetchInstructionFor(f, instructions)
			instructions = newInstructions
			m2Queue = append(m2Queue, matched...)
		} else if betweenRe.MatchString(instruction) {
			marker, b := parseBetween(instruction)
			coord1, ok1 := coords[b[0]]
			coord2, ok2 := coords[b[1]]
			if ok1 && ok2 {
				x := (coord1[0] + coord2[0]) / 2
				y := (coord1[1] + coord2[1]) / 2
				coords[marker] = []int{x, y}
				continue
			}

			for _, v := range b {
				matched, newInstructions := fetchInstructionFor(v, instructions)
				instructions = newInstructions
				m2Queue = append(m2Queue, matched...)
			}
		}

		m2Queue = append(m2Queue, instruction)
	}

	coord1, ok1 := coords[markers[0]]
	coord2, ok2 := coords[markers[1]]
	var x, y int
	if ok1 && ok2 {
		x = (coord1[0] + coord2[0]) / 2
		y = (coord1[1] + coord2[1]) / 2
	} else if ok1 {
		log.Fatalf("missing coordinate for %s", markers[1])
	} else {
		log.Fatalf("missing coordinate for %s", markers[0])
	}

	return x, y
}

func markerRe(s string) *regexp.Regexp {
	return regexp.MustCompile(`\b` + regexp.QuoteMeta(s) + `\b`)
}

func parseAt(s string) (string, []int) {
	marker, loc, _ := strings.Cut(s, " is at ")
	coord := strings.Split(loc, ",")

	x, err := strconv.Atoi(string(coord[0]))
	if err != nil {
		log.Fatal(err)
	}

	y, err := strconv.Atoi(string(coord[1]))
	if err != nil {
		log.Fatal(err)
	}

	return marker, []int{x, y}
}

func parseFrom(s string) (string, string, []int) {
	split := strings.Split(s, " ")
	coord := strings.Split(split[2], ",")

	x, err := strconv.Atoi(coord[0])
	if err != nil {
		log.Fatal(err)
	}

	y, err := strconv.Atoi(coord[1])
	if err != nil {
		log.Fatal(err)
	}

	return split[0], split[4], []int{x, y}
}

func parseBetween(s string) (string, []string) {
	marker, b, _ := strings.Cut(s, " is between ")

	return marker, strings.Split(b, " and ")
}

func fetchInstructionFor(marker string, instructions []string) ([]string, []string) {
	re := markerRe(marker)
	matched := make([]string, 0, len(instructions))
	newInstructions := make([]string, 0, len(instructions))
	for _, v := range instructions {
		if re.MatchString(v) {
			matched = append(matched, v)
		} else {
			newInstructions = append(newInstructions, v)
		}
	}

	return matched, newInstructions
}
