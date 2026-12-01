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
	numbers, err := readInput("./day_1/input_dusty_shed")
	if err != nil {
		panic(err)
	}
	fmt.Println("Code:")
	fmt.Println(calcCode(numbers))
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
	first_least_common := crate{value: 0, count: 0}
	second_least_common := crate{value: 0, count: 0}
	third_least_common := crate{value: 0, count: 0}
	var temp crate

	for len(numbers) != 0 {
		temp.value = numbers[0]
		temp.count = 100
		for _, num2 := range numbers {
			if num2 == temp.value {
				temp.count--
			}
		}
		if temp.count > third_least_common.count {
			third_least_common, temp = temp, third_least_common
		}

		if third_least_common.count > second_least_common.count {
			second_least_common, third_least_common = third_least_common, second_least_common
		}

		if second_least_common.count > first_least_common.count {
			first_least_common, second_least_common = second_least_common, first_least_common
		}
		numbers = removeCounted(numbers, numbers[0])
	}
	fmt.Printf("first least common: %d count: %d \n", first_least_common.value, (100 - first_least_common.count))
	fmt.Printf("second least common: %d count: %d \n", second_least_common.value, (100 - second_least_common.count))
	fmt.Printf("third least common: %d count: %d \n", third_least_common.value, (100 - second_least_common.count))
	return first_least_common.value * second_least_common.value * third_least_common.value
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
