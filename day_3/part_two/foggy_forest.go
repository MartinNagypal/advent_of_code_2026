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
	count := 0
	for y, _ := range data {
		for x, _ := range data[y] {
			for dx := 1; dx < len(data[y]); dx++ {
				for dy, _ := range data {
					if isTree(data, x, y) && isTree(data, x+dx, y+dy) && isTree(data, x+dx-dy, y+dy+dx) && isTree(data, x-dy, y+dx) {
						count++
					}
				}
			}

		}
	}
	return count
}

func isTree(data []string, x, y int) bool {
	if y < 0 || y >= len(data) {
		return false
	}
	if x < 0 || x >= len(data[y]) {
		return false
	}
	return string(data[y][x]) == "#"
}
