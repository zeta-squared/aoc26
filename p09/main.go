package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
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
	b, err := buff.ReadString('\n')
	if err != nil {
		fmt.Println(err)
	}

	buttons := strings.Split(b[:len(b)-1], " ")
	calculations := make(map[int]struct{})
	combination := make([]string, 3)

	for i := range buttons {
		combination[0] = buttons[i]
		result, _ := calculate(0, combination[0])
		calculations[result] = struct{}{}
		for j := range buttons {
			combination[1] = buttons[j]
			result, _ := calculate(0, combination[0])
			result, _ = calculate(result, combination[1])
			calculations[result] = struct{}{}
			for k := range buttons {
				combination[2] = buttons[k]
				result, _ := calculate(0, combination[0])
				result, _ = calculate(result, combination[1])
				result, _ = calculate(result, combination[2])
				calculations[result] = struct{}{}
			}
		}
	}

	total := 0
	for k := range calculations { 
		total += k
	}

	return total
}

func calculate(init int, button string) (int, error) {
	if (strings.Contains(button, "*")) {
		i, err := strconv.Atoi(button[2:len(button)-1])
		if err != nil {
			return 0, err
		}

		return init * i, nil
	} else if (strings.Contains(button, "/")) {
		i, err := strconv.Atoi(button[2:len(button)-1])
		if err != nil {
			return 0, err
		}

		return init / i, nil
	} else if (strings.Contains(button, "oct")) {
		s := strconv.FormatInt(int64(init), 8)
		i, err := strconv.Atoi(s)
		if err != nil {
			return 0, err
		}

		return i, nil
	} else if (strings.Contains(button, "bksp")) {
		if init < 10 {
			return 0, nil
		}

		s := strconv.Itoa(init)
		i, err := strconv.Atoi(s[:len(s)-1])
		if err != nil {
			return 0, err
		}

		return i, nil
	} else if (strings.Contains(button, "->")) {
		numbers := strings.Split(button, "->")
		numbers[0] = numbers[0][1:]
		numbers[1] = numbers[1][:len(numbers[1])-1]
		s := strconv.Itoa(init)

		s = strings.ReplaceAll(s, numbers[0], numbers[1])
		i, err := strconv.Atoi(s)
		if err != nil {
			return 0, err
		}

		return i, nil
	}

	i, err := strconv.Atoi(button[1:len(button)-1])
	if err != nil {
		return 0, err
	}

	return (init * 10) + i, nil
}
