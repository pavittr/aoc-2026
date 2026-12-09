package main

import (
	"aoc-2026/utils"
	"fmt"
	"os"
	"sort"
	"strings"
)

func main() {
	testlist := utils.ReadList("day1." + os.Args[1])

	items := utils.MakeIntBucketList(testlist)

	if len(os.Args) > 2 && strings.HasPrefix("r", strings.ToLower(os.Args[2])) {
		sort.Sort(sort.Reverse(items))
	} else {
		sort.Sort(items)

	}

	fmt.Println(items)

	fmt.Printf("Top three as a multiple: %d\n", items[0].Key*items[1].Key*items[2].Key)
}
