package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Vector2D struct {
	x int
	y int
}

func main() {
	file, _ := os.Open("./input.txt")
	defer file.Close()

	treeMap := fileTo2DSlice(file)

	done := make(map[string]bool)
	pairs := make(map[string]bool)

	const tree = "#"
	const ground = "."

search:
	for i, row := range treeMap {
		for j, element := range row {
			if element == tree {
				var topLeft = &Vector2D{j, i}
				var topRight *Vector2D
				var bottomLeft *Vector2D
				var bottomRight *Vector2D
				var distance int

				next := j + 1
				for jj, shootRight := range row[next:] {
					if shootRight == tree {
						topRight = &Vector2D{jj + next, i}
						pairKey := fmt.Sprintf("%v%v", topLeft, topRight)
						if pairs[pairKey] {
							continue
						}

						distance = topRight.x - topLeft.x
						pairs[pairKey] = true
						break
					}
				}

				found := distance > 0
				if found {
					bottomLeft = &Vector2D{topLeft.x, topLeft.y + distance}
					bottomRight = &Vector2D{topRight.x, topRight.y + distance}

					outsideBounds := bottomLeft.y >= len(treeMap)
					if !outsideBounds {
						bottomLeftIsTree := treeMap[bottomLeft.y][bottomLeft.x] == tree
						bottomRightIsTree := treeMap[bottomRight.y][bottomRight.x] == tree

						if bottomLeftIsTree && bottomRightIsTree {
							key := fmt.Sprintf("%v%v%v%v", topLeft, topRight, bottomLeft, bottomRight)
							done[key] = true
							goto search
						}
					}
				}
			}
		}
	}

	fmt.Printf("Solution: %v\n", len(done))
	// for m := range done {
	// 	fmt.Printf("Key: %v\n", m)
	// }
}

func fileTo2DSlice(file *os.File) [][]string {
	scanner := bufio.NewScanner(file)

	var treeMap [][]string

	for scanner.Scan() {
		line := scanner.Text()
		row := strings.Split(line, "")
		treeMap = append(treeMap, row)
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return treeMap
}
