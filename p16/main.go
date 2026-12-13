package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	fileName := os.Args[1]

	pass := run(fileName)

	fmt.Println(pass)
}

func run(fileName string) string {
	b, err := os.Open(fileName)
	if err != nil {
		log.Fatal(err)
	}

	buff := bufio.NewReader(b)

	s, err := buff.ReadString('\n')
	if err != nil {
		log.Fatal(err)
	}

	split := strings.Split(s[:len(s)-1], " ")
	seed := []byte(split[1])

	var start, length int
	for i := range 2 {
		s, err := buff.ReadString('\n')
		if err != nil {
			log.Fatal(err)
		}

		split = strings.Split(s[:len(s)-1], " ")
		switch i {
		case 0:
			start, err = strconv.Atoi(split[2])
			start += 100000000000000
			if err != nil {
				log.Fatal(err)
			}
		default:
			length, err = strconv.Atoi(split[2])
			if err != nil {
				log.Fatal(err)
			}
		}
	}

	target := start + length
	passIndices := make([]int, length)
	maxIndex := 0
	for i := range length {
		passIndices[i] = start - 1 + i
		maxIndex = max(maxIndex, passIndices[i])
	}

	fmt.Println(passIndices, maxIndex)

	for i := 1; i > 0; i++ {
		sum := ((1 + i) * i) / 2
		if sum + len(seed) >= target {
			start = i + sum + len(seed) - start - length
			target = start + length
			maxIndex = 0
			for j := range length {
				if start + j > (i - 1) * 2 {
					passIndices[j] = i - 2
					continue
				} else {
					passIndices[j] = start + j
				}

				maxIndex = max(maxIndex, passIndices[j])
			}
			break
		}
	}

	for i := 0; i >= 0; i += 2 {
		for j := i; j >= (i / 2); j-- {
			seed = append(seed, seed[j])
		}

		if len(seed) > maxIndex {
			break
		}
	}

	pass := make([]byte, 0, length)
	for _, v := range passIndices {
		pass = slices.Concat([]byte{seed[v]}, pass)
	}

	return string(pass)
}
