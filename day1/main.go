package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

/* Helper for checking errors*/
func check(e error) {
	if e != nil {
		panic(e)
	}
}

func readInput() []int {
	data, err := os.Open("actual.txt")
	check(err)

	defer data.Close()

	scanner := bufio.NewScanner(data)

	var lines []int

	for scanner.Scan() {
		var line int

		// Scans the line into the type denoted by %d (base 10 integer)
		_, err := fmt.Sscanf(scanner.Text(), "%d", &line)
		check(err)

		lines = append(lines, line)
	}

	check(scanner.Err())

	return lines
}

func countOccurances(lines []int) []Occurances {
	// Key is the number, value is occurance count
	sums := make(map[int]int)
	var occurances []Occurances

	// Doing it into a map first makes the code nicer
	for _, key := range lines {
		// Don't need to check for presense of 'key' because it will default to its zero value '0' on first access
		sums[key] += 1
	}

	// Then into an array for sorting later
	for id, value := range sums {
		occurances = append(occurances, Occurances{id, value})
	}

	return occurances
}

type Occurances struct {
	Id    int
	Count int
}

func findTopOccurances(occurances []Occurances, topN int) []Occurances {
	sort.Slice(occurances, func(i, j int) bool { return occurances[i].Count > occurances[j].Count })

	return occurances[:topN]
}

func findBottomOccurances(occurances []Occurances, bottomN int) []Occurances {
	sort.Slice(occurances, func(i, j int) bool { return occurances[i].Count > occurances[j].Count })

	startFrom := len(occurances) - bottomN

	return occurances[startFrom:]
}

func main() {
	lines := readInput()

	occurances := countOccurances(lines)

	topOccurances := findTopOccurances(occurances, 3)

	bottomOccurances := findBottomOccurances(occurances, 3)

	resultTop := 1

	for i := range topOccurances {
		resultTop = resultTop * topOccurances[i].Id
	}

	fmt.Println("Top: ", resultTop)

	resultBottom := 1

	for i := range bottomOccurances {
		resultBottom = resultBottom * bottomOccurances[i].Id
	}

	fmt.Println("Bottom: ", resultBottom)
}
