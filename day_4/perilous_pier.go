package main

import (
	"fmt"
	"os"
	"strings"
)

var path_input = "./day_4/input_perilous_pier"

func main() {
	lines := readInput(path_input)
	noNewlineList := removeBreaklines(lines)
	fmt.Printf("Code Part 1: %d \n", calculcate(lines))
	fmt.Printf("Code Part 2: %d \n", calculcate(noNewlineList))
}

func readInput(path string) []string {
	data, _ := os.ReadFile(path)
	lines := strings.Split(string(data), "\n")
	return lines
}

// for part 2, choose slice so its compatible with the calculate function from part 1
func removeBreaklines(lines []string) []string {
	newList := make([]string, 1)
	newList[0] = ""
	for _, line := range lines {
		newStr := fmt.Sprintf("%s%s", newList[0], line)
		newList[0] = newStr
	}
	return newList
}

// splits the string into chunks of the size n
func splitStringListN(line string, n int) []string {
	var chunks []string
	for i := 0; i < len(line); i += n {
		end := i + n
		if end > len(line) {
			end = len(line)
		}
		chunk := line[i:end]
		chunks = append(chunks, chunk)
	}
	return chunks
}

// checks if chunks of a line match
func matchChunk(chunks []string) bool {
	for column := 0; column < len(chunks[0]); column++ {
		//starts with pattern ? because it matches until a character is found
		pattern := "?"
		for index, _ := range chunks {
			if column >= len(chunks[index]) {
				continue
			}
			//if the pattern is ? but the chunks character is not ? than update the variable pattern to the new character
			if pattern == "?" && string(chunks[index][column]) != "?" {
				pattern = string(chunks[index][column])
			}
			if string(chunks[index][column]) == pattern || string(chunks[index][column]) == "?" {
				continue
			}
			return false
		}
	}
	return true
}

func calcLine(line string) int {
	//splits chunks into sizes of 1-length to check trough
	for i := 1; i <= len(line); i++ {
		chunks := splitStringListN(line, i)
		match := matchChunk(chunks)
		if match {
			return len(chunks[0])
		}
	}
	return len(line)
}

func calculcate(lines []string) int {
	sum := 0
	//sums the amount of instructions needed for all lines
	for _, line := range lines {
		sum += calcLine(line)
	}
	return sum
}
