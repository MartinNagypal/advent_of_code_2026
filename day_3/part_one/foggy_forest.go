package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Printf("Squares: %d", countSquares())
}

func readFile(path string) []string {
	file, _ := os.ReadFile(path)
	data := strings.Split(string(file), "\n")
	return data
}

func countSquares() int {
	data := readFile("./day_3/input_foggy_forest")
	size := 2
	count := 0
	for size <= len(data) {
		for index, _ := range data {
			for char, _ := range data[index] {
				if char+size-1 >= len(data[index]) || index+size-1 >= len(data) {
					break
				}
				if string(data[index][char]) == "#" && string(data[index][char+size-1]) == "#" && string(data[index+size-1][char]) == "#" && string(data[index+size-1][char+size-1]) == "#" {
					count++
				}
			}
		}
		size++
	}
	return count
}
