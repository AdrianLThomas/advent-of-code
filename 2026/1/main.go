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
//
	a, _ := strconv.Atoi(sorted[0])
	b, _ := strconv.Atoi(sorted[1])
	c, _ := strconv.Atoi(sorted[2])
	x, _ := strconv.Atoi(sorted[len(sorted)-1])
	y, _ := strconv.Atoi(sorted[len(sorted)-2])
	z, _ := strconv.Atoi(sorted[len(sorted)-3])

	fmt.Printf("   Top 3: %v, %v and %v\n", a,b,c)
	fmt.Printf("Bottom 3: %v, %v and %v\n", x,y,z)

	fmt.Printf("Part 1 Result: %v\n",a*b*c)
	fmt.Printf("Part 2 Result: %v\n",x*y*z)
}
