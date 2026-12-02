package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type crate struct {
	value int
	count int
}

func main() {
	numbers, err := readInput("./day_1/test_input")
	if err != nil {
		panic(err)
	}
	code := calcCode(numbers)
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

func calcCode(numbers []int) int {
	first_common := crate{value: 0, count: 0}
	second_common := crate{value: 0, count: 0}
	third_common := crate{value: 0, count: 0}
	temp := crate{value: 0, count: 0}

	for len(numbers) != 0 {
		temp.value = numbers[0]
		temp.count = 0
		for _, num2 := range numbers {
			if num2 == temp.value {
				temp.count++
			}
		}
		if temp.count > third_common.count {
			third_common, temp = temp, third_common
		}

		if third_common.count > second_common.count {
			second_common, third_common = third_common, second_common
		}

		if second_common.count > first_common.count {
			first_common, second_common = second_common, first_common
		}
		numbers = removeCounted(numbers, numbers[0])
	}
	fmt.Printf("first common: %d count: %d \n", first_common.value, first_common.count)
	fmt.Printf("second common: %d count: %d \n", second_common.value, second_common.count)
	fmt.Printf("third common: %d count: %d \n", third_common.value, second_common.count)
	return first_common.value * second_common.value * third_common.value
}

func removeCounted(numbers []int, value int) []int {
	var newSlice []int
	for _, num := range numbers {
		if num == value {
			continue
		}
		newSlice = append(newSlice, num)
	}
	return newSlice
}
