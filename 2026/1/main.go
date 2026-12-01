package main

import (
	"bufio"
	"os"
	"cmp"
	"slices"
	"strconv"
	"fmt"
)

func main() {
	file, _ := os.Open("./input.txt")
	defer file.Close()

	scanner := bufio.NewScanner(file)
	gizmos := make(map[string]int)

	for scanner.Scan() {
		key := scanner.Text()
		gizmos[key]++
	}

	if err := scanner.Err(); err != nil {
    	panic(err)
	}

	sorted := make([]string, 0, len(gizmos))
	for k := range gizmos {
		sorted = append(sorted, k)
	}
	slices.SortFunc(sorted, func(a, b string) int {
		return -cmp.Compare(gizmos[a], gizmos[b])
	})

	fmt.Printf("Top 3: %v, %v and %v\n", sorted[0], sorted[1], sorted[2])
	a, _ := strconv.Atoi(sorted[0])
	b, _ := strconv.Atoi(sorted[1])
	c, _ := strconv.Atoi(sorted[2])
	fmt.Printf("Result: %v",a*b*c)
}
