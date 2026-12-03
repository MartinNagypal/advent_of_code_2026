package main

import (
	"fmt"
	"os"
)
import "strings"

var PATH_P1 = "./day_3/input_foggy_forest"
var PATH_P2 = "./day_3/input_test"

type Tree struct {
	x int
	y int
}

func main() {
	data_p1 := readFile(PATH_P1)
	data_p2 := readFile(PATH_P2)
	fmt.Printf("Part 1: %d \nPart 2: %d", calculate(true, data_p1), calculate(false, data_p2))
}

func readFile(path string) []string {
	file, _ := os.ReadFile(path)
	data := strings.Split(string(file), "\n")
	return data
}

func createTreeMap(data []string) map[Tree]bool {
	trees := make(map[Tree]bool)
	for ky := range data {
		for kx := range data[ky] {
			if string(data[ky][kx]) == "#" {
				trees[Tree{x: kx, y: ky}] = true
			}
		}
	}
	return trees
}

func calculate(part1 bool, data []string) int {
	count := 0
	trees := createTreeMap(data)
	//calulcate part 1
	if part1 {
		size := 1
		for size < len(data) {
			for k, _ := range trees {
				if exists(trees, k.x+size, k.y) && exists(trees, k.x+size, k.y+size) && exists(trees, k.x, k.y+size) {
					count++
				}
			}
			size++
		}
		return count
	}
	//calculate part 2
	for kA, _ := range trees {
		for kB, _ := range trees {
			vAB := Tree{x: kB.x - kA.x, y: kB.y - kA.y}
			if vAB.x <= 0 || vAB.y < 0 {
				continue
			}
			vBCAD := Tree{x: -vAB.y, y: vAB.x}
			if exists(trees, kA.x+vBCAD.x, kA.y+vBCAD.y) && exists(trees, kB.x+vBCAD.x, kB.y+vBCAD.y) {
				count++
			}
		}
	}
	return count
}

func exists(trees map[Tree]bool, kx, ky int) bool {
	return trees[Tree{x: kx, y: ky}]
}
