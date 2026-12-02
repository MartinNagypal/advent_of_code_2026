package main

import (
	"fmt"
	"os"
)

const path = "./day_2/test_input"

var waypoints = map[string]int{"r": 1, "o": 2, "y": 3, "g": 4, "b": 5, "v": 6}

type max_travel struct {
	char     string
	distance int
	index    int
}

func main() {
	fmt.Println(calcDistance())
}

func readInput(path string) ([]string, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var data []string
	for _, char := range file {
		data = append(data, string(char))
	}
	return data, nil
}

func calcDistance() int {
	data := rearrange()
	initial_position := "r"
	distance := calcTravel(initial_position, data[0])
	for index, char := range data {
		if index+1 >= len(data) {
			return distance
		}
		distance += calcTravel(char, data[index+1])
	}
	return distance
}

func calcTravel(a, b string) int {
	//calculate travel distance between 2 points
	if waypoints[b] <= waypoints[a] {
		return waypoints[b] - waypoints[a] + 6
	}
	return waypoints[b] - waypoints[a]
}

func rearrange() []string {
	//since starts with "r" sort from r to highest
	var waypoints = map[string]int{"r": 1, "o": 6, "y": 5, "g": 4, "b": 3, "v": 2}
	data, _ := readInput(path)
	fmt.Println(data)
	changed := 1
	for changed != 0 {
		changed = 0
		for i := 1; i < len(data); i++ {
			if waypoints[data[i]] < waypoints[data[i-1]] {
				data[i], data[i-1] = data[i-1], data[i]
				changed = 1
			}
		}
	}
	fmt.Println(data)
	return data
}
