package main

import (
	"aoc-2026/utils"
	"fmt"
	"os"
	"strings"
)

func main() {
	fileData := utils.ReadFile("day2." + os.Args[1])

	stepCount := 0

	order := "roygbv"

	if len(os.Args) > 2 {

		// Count how many times each character appears and then stamp those out
		rCount, oCount, yCount, gCount, bCount, vCount := 0, 0, 0, 0, 0, 0

		for _, step := range fileData {
			switch step {
			case 'r':
				rCount++
			case 'o':
				oCount++
			case 'y':
				yCount++
			case 'g':
				gCount++
			case 'b':
				bCount++
			case 'v':
				vCount++

			}
		}
// best order is rvbgyo
		fileData = fmt.Sprintf("%s%s%s%s%s%s",
			strings.Repeat("r", rCount),
			strings.Repeat("v", vCount),
			strings.Repeat("b", bCount),
			strings.Repeat("g", gCount),
			strings.Repeat("y", yCount),
			
			strings.Repeat("o", oCount))

	}

	for _, nextOneToFind := range string(fileData) {
		// find where we are in the order, then find the "next" element (which coudl mean goign back tot he start)
		// if this one matches, then increment and we are done
		// if it doesn't, move the order offset forward by one and check again
		// oh, this is a for loop over the order
		// but the for loop might be offset, so we only need to step through the loop however many times,
		for i := 1; i <= len(order); i++ {
			positionInOrder := (stepCount + i) % len(order)

			nextRune := rune(order[positionInOrder])
			if nextRune == nextOneToFind {
				stepCount += i
				break

			}

		}

	}

	fmt.Println(stepCount)

}
