package main

import (
	"fmt"
	"os"
)

func main() {
	distance := calcDistance()
	fmt.Println(distance)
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
	data, _ := readInput("./day_2/input_day_2")
	initial_position := "r"
	distance := calcTravel(initial_position, data[0])
	for index, char := range data {
		if index+1 >= len(data) {
			return distance
		}
		distance = distance + calcTravel(char, data[index+1])
	}
	return distance
}

func calcTravel(a, b string) int {
	waypoints := map[string]int{"r": 1, "o": 2, "y": 3, "g": 4, "b": 5, "v": 6}
	if waypoints[b] <= waypoints[a] {
		return waypoints[b] - waypoints[a] + 6
	}
	return waypoints[b] - waypoints[a]
}
