package main

import (
	"2026/microwave"
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	file, _ := os.Open("./input.txt")
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		line = strings.ReplaceAll(line, "[", "")
		line = strings.ReplaceAll(line, "]", "")
		instructions := strings.Split(line, " ")

		m := microwave.NewMicrowave(instructions)
		for _, b := range m.Buttons {
			fmt.Println(b)
		}
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

}
