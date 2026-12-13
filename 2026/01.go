package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

func ReadNumbersFromFile(path string) ([]int, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open file %q: %w", path, err)
	}
	defer file.Close()

	var numbers []int
	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		num, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("parse integer on line %d: %w", lineNum, err)
		}
		numbers = append(numbers, num)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan file %q: %w", path, err)
	}

	return numbers, nil
}

func buildStats(numbers []int) [][]int {
	stats := [][]int{}

	for _, v := range numbers {
		found := false
		for m, n := range stats {
			if n[0] == v {
				found = true
				stats[m][1]++
				continue
			}
		}
		if !found {
			stats = append(stats, []int{v, 1})
		}
	}
	return stats
}

func getNHighest(numbers [][]int, n int) []int {
	var highestNumbers []int
	var highestId int
	var out []int

	highestCounter := math.MinInt

	for n > 0 {
		for _, v := range numbers {
			id, counter := v[0], v[1]
			if slices.Contains(out, id) {
				continue
			}
			if counter > highestCounter {
				highestCounter = counter
				highestId = id
			}
		}
		highestNumbers = append(highestNumbers, highestId)
		out = append(out, highestId)
		n--
		highestCounter = math.MinInt
	}
	return highestNumbers
}

func getNLowest(numbers [][]int, n int) []int {
	var lowestIds []int
	var lowestId int
	var out []int
	lowestCounter := math.MaxInt

	for n > 0 {
		for _, v := range numbers[1:] {
			id, counter := v[0], v[1]
			// fmt.Printf("%d, %d\n", id, counter)
			if slices.Contains(out, id) {
				continue
			}
			if counter < lowestCounter {
				lowestCounter = counter
				lowestId = id
			}
		}
		lowestIds = append(lowestIds, lowestId)
		out = append(out, lowestId)
		n--
		lowestCounter = math.MaxInt
	}
	return lowestIds
}

func day_01() {
	input, err := ReadNumbersFromFile("./inputs/01.txt")
	if err != nil {
		panic("panic at the disco")
	}

	stats := buildStats(input)

	highest := getNHighest(stats, 3)
	fmt.Printf("Ids with highest counters: %d\n", highest)
	fmt.Printf("Computed value: %d\n", highest[0]*highest[1]*highest[2])

	lowest := getNLowest(stats, 3)
	fmt.Printf("Ids with lowest counters: %d\n", lowest)
	fmt.Printf("Computed value: %d\n", lowest[0]*lowest[1]*lowest[2])
}
