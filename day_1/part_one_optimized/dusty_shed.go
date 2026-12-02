package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type crate struct {
	key   int
	value int
}

func main() {
	numbers, err := readInput("./day_1/test_input")
	if err != nil {
		panic(err)
	}
	code := calcCode(mapNumbers(numbers))
	fmt.Println("Code:")
	fmt.Println(code)
}

func readInput(path string) ([]int, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(file), "\n")

	var numbers []int

	for _, line := range lines {
		if line == "" {
			continue
		}
		conv, err := strconv.Atoi(line)
		if err != nil {
			return nil, err
		}
		numbers = append(numbers, conv)
	}
	return numbers, nil
}

func mapNumbers(numbers []int) map[int]int {
	numMap := make(map[int]int)
	for _, num := range numbers {
		_, exists := numMap[num]
		if exists {
			numMap[num] = numMap[num] + 1
			continue
		}
		numMap[num] = 1
	}
	return numMap
}

func calcCode(numbers map[int]int) int {
	first_common := crate{key: 0, value: 0}
	second_common := crate{key: 0, value: 0}
	third_common := crate{key: 0, value: 0}

	for key, value := range numbers {
		if value > third_common.value {
			third_common.value = value
			third_common.key = key
		}
		if third_common.value > second_common.value {
			third_common, second_common = second_common, third_common
		}
		if second_common.value > first_common.value {
			second_common, first_common = first_common, second_common
		}
	}

	return first_common.key * second_common.key * third_common.key
}
