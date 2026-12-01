package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
)

func main() {
	file, _ := os.Open("input.txt")
	defer file.Close()

	counts := make(map[int]int)
	var num int

	for {
		_, err := fmt.Fscan(file, &num)
		if err != nil {
			break
		}
		counts[num]++
	}

	top := slices.SortedFunc(maps.Keys(counts), func(a, b int) int {
		return cmp.Or(cmp.Compare(counts[b], counts[a]), cmp.Compare(a, b))
	})

	println(top)
	top3 := top[:3]
	println(top3)

	multipliedNums := 1

	for _, val := range top3 {
		multipliedNums *= val
	}

	println(multipliedNums)

}

// AI VERSION

// package main

// import (
// 	"bufio"
// 	"cmp"
// 	"fmt"
// 	"io"
// 	"log"
// 	"maps"
// 	"os"
// 	"slices"
// 	"strconv"
// )

// func main() {
// 	file, err := os.Open("input.txt")
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	defer file.Close()

// 	top3, product, err := topFrequentProduct(file, 3)
// 	if err != nil {
// 		log.Fatal(err)
// 	}

// 	fmt.Println("Top 3:", top3)
// 	fmt.Println("Product:", product)
// }

// func topFrequentProduct(r io.Reader, n int) ([]int, int, error) {
// 	counts := make(map[int]int)

// 	scanner := bufio.NewScanner(r)
// 	scanner.Split(bufio.ScanWords)

// 	for scanner.Scan() {
// 		num, err := strconv.Atoi(scanner.Text())
// 		if err != nil {
// 			return nil, 0, fmt.Errorf("invalid integer %q: %w", scanner.Text(), err)
// 		}
// 		counts[num]++
// 	}
// 	if err := scanner.Err(); err != nil {
// 		return nil, 0, err
// 	}

// 	if len(counts) == 0 || n <= 0 {
// 		return nil, 0, nil
// 	}

// 	ranked := slices.SortedFunc(maps.Keys(counts), func(a, b int) int {
// 		return cmp.Or(cmp.Compare(counts[b], counts[a]), cmp.Compare(a, b))
// 	})

// 	top := ranked[:min(n, len(ranked))]

// 	product := 1
// 	for _, num := range top {
// 		product *= num
// 	}

// 	return top, product, nil
// }
