// package main

// import (
// 	"bufio"
// 	"fmt"
// 	"log"
// 	"os"
// 	"strings"
// )

// func main() {
// 	colorIndex := map[rune]int{
// 		'r': 0,
// 		'o': 1,
// 		'y': 2,
// 		'g': 3,
// 		'b': 4,
// 		'v': 5,
// 	}

// 	file, err := os.Open("input.txt")
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	defer file.Close()

// 	scanner := bufio.NewScanner(file)
// 	if !scanner.Scan() {
// 		if err := scanner.Err(); err != nil {
// 			log.Fatal(err)
// 		}
// 		return
// 	}

// 	fileString := strings.TrimSpace(scanner.Text())

// 	travel := 0
// 	currentLetter := 'r'

// 	for _, char := range fileString {
// 		previousLetter := currentLetter
// 		currentLetter = char

// 		diff := colorIndex[currentLetter] - colorIndex[previousLetter]
// 		if diff > 0 {
// 			travel += diff
// 		} else {
// 			travel += diff + 6
// 		}
// 	}

// 	fmt.Println(travel)
// }


package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func stepDistance(pos, target int) int {
	diff := target - pos
	if diff > 0 {
		return diff
	}
	return diff + 6
}

func main() {
	colorIndex := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			log.Fatal(err)
		}
		return
	}

	fileString := strings.TrimSpace(scanner.Text())

	counts := make(map[rune]int)
	for _, ch := range fileString {
		counts[ch]++
	}

	pos := 0
	travel := 0

	for len(fileString) > 0 {
		bestDist := -1
		var bestChar rune

		for ch, count := range counts {
			if count == 0 {
				continue
			}
			d := stepDistance(pos, colorIndex[ch])
			if d > bestDist {
				bestDist = d
				bestChar = ch
			}
		}

		if bestDist == -1 {
			break
		}

		travel += bestDist
		pos = colorIndex[bestChar]
		counts[bestChar]--
		fileString = fileString[:len(fileString)-1]
	}

	fmt.Println(travel)
}