package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
)

type Operation = string
type Inequality = string

const (
	SUM Operation = "sum"
	SUBTRACT Operation = "subtract"
)

const (
	GT Inequality = "gt"
	LT Inequality = "lt"
)

type Instruction struct {
	operation Operation
	operand int
	hasConditional bool
	inequality Inequality
	bound int
}

func main() {
	fileName := os.Args[1]

	id := run(fileName)

	fmt.Println(id)
}

func run(fileName string) int {
	b, err := os.Open(fileName)
	if err != nil {
		log.Fatal(err)
	}

	buff := bufio.NewReader(b)
	instructions := make([]Instruction, 0, 100)
	for {
		instruction, err := buff.ReadString('\n')
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}

			log.Fatal(err)
		}

		instructions = append(instructions, parseInstruction(instruction[:len(instruction)-1]))
	}

	acc := 2026
	for _, instruction := range instructions {
		acc = applyInstruction(acc, instruction)
	}

	return acc
}

func parseInstruction(s string) Instruction {
	split := strings.Split(s, " if ")
	instruction := Instruction{ hasConditional: false }
	if len(split) == 2 {
		instruction.hasConditional = true
		var bound int
		var err error
		if strings.Contains(split[1], "<") {
			instruction.inequality = LT
			operands := strings.Split(split[1], " < ")
			bound, err = strconv.Atoi(operands[1])
		} else {
			instruction.inequality = GT
			operands := strings.Split(split[1], " > ")
			bound, err = strconv.Atoi(operands[1])
		}

		if err != nil {
			log.Fatal(err)
		}

		instruction.bound = bound
	}

	split = strings.Split(split[0], " = ")
	var operand int
	var err error
	switch strings.Contains(split[1], "+") {
	case true:
		instruction.operation = SUM
		operands := strings.Split(split[1], " + ")
		operand, err = strconv.Atoi(operands[1])
	default:
		instruction.operation = SUBTRACT
		operands := strings.Split(split[1], " - ")
		operand, err = strconv.Atoi(operands[0])
	}

	if err != nil {
		log.Fatal(err)
	}

	instruction.operand = operand

	return instruction
}

func applyInstruction(acc int, instruction Instruction) int {
	if (instruction.hasConditional) {
		if instruction.inequality == "gt" && acc > instruction.bound {
			return arithmetic(acc, instruction)
		} else if instruction.inequality == "lt" && acc < instruction.bound {
			return arithmetic(acc, instruction)
		} else {
			return acc
		}
	}

	return arithmetic(acc, instruction)
}

func arithmetic(acc int, instruction Instruction) int {
	switch instruction.operation {
	case "sum":
		return acc + instruction.operand
	default:
		return instruction.operand - acc
	}
}
