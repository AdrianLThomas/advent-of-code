package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	file, _ := os.Open("./input.txt")
	defer file.Close()

	scanner := bufio.NewScanner(file)
	w := NewWaypoint("roygbv")

	for scanner.Scan() { // TODO - only need 1 line anyway
		line := scanner.Text()
		program := strings.Split(line, "")
		dist := 0

	routine:
		for _, instruction := range program {
			for colour := range w.All() {
				dist++

				if instruction != colour {
					continue
				}

				continue routine
			}
		}
		dist-- // remove the overcount

		fmt.Printf("Part 1: %v\n", dist)
		fmt.Printf("Part 2: %v\n", "??")
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

}
