package main

import (
	"fmt"
	"os"
)

const path = "./day_2/input_day_2"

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
	waypoints := map[string]int{"r": 1, "o": 2, "y": 3, "g": 4, "b": 5, "v": 6}
	if waypoints[b] <= waypoints[a] {
		return waypoints[b] - waypoints[a] + 6
	}
	return waypoints[b] - waypoints[a]
}

func rearrange() []string {
	data, _ := readInput(path)
	var max max_travel
	index := 0
	char := "r"
	var temp int

	//calculate the first element
	for i, wp := range data {
		temp = calcTravel(char, wp)
		if max.distance < temp {
			max.char = wp
			max.distance = temp
			max.index = i
		}
	}
	data[0], data[max.index] = data[max.index], data[0]

	//calculated the furthest element for each waypoint in the instruction
	for index < len(data) {
		max.distance = 0
		char = data[index]
		//if the index is greater than the datas length, return the rearranged list
		if index+1 >= len(data) {
			return data
		}
		//calculate atfer the index, beacuse left side is already sorted
		for i := index + 1; i < len(data); i++ {
			temp = calcTravel(char, data[i])
			if max.distance < temp {
				max.char = data[i]
				max.distance = temp
				max.index = i
			}
		}
		data[index+1], data[max.index] = data[max.index], data[index+1]
		index++
	}
	return data
}
