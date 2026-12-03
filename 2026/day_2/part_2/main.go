package main

import (
	"bufio"
	"cmp"
	"flag"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
)

func main() {
	inputFile := flag.String("file", "input.txt", "input file")
	if *inputFile == "" {
		log.Fatal("abort, no input file")
	}

	coloursMap := map[string]int{
		"o": 1,
		"y": 2,
		"g": 3,
		"b": 4,
		"v": 5,
		"r": 6,
	}

	f, err := os.Open(*inputFile)
	if err != nil {
		fmt.Printf("couldn't open file: %v", err)
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Split(bufio.ScanBytes)

	inputColourMap := make(map[string]int)

	for scanner.Scan() {
		colour := scanner.Text()
		inputColourMap[colour]++
	}

	sortedKeys := slices.SortedFunc(maps.Keys(inputColourMap), func(a, b string) int {
		return cmp.Compare(coloursMap[b], coloursMap[a])
	})

	currentColour := "r"
	distance := 0
	for _, colour := range sortedKeys {
		for i := 0; i < inputColourMap[colour]; i++ {
			if _, ok := coloursMap[colour]; !ok {
				continue
			}

			if colour == currentColour {
				distance += 6
				currentColour = colour
				continue
			}

			if coloursMap[colour]-coloursMap[currentColour] < 0 {
				distance += (coloursMap[colour] - coloursMap[currentColour]) + 6
				currentColour = colour
				continue
			}

			distance += coloursMap[colour] - coloursMap[currentColour]
			currentColour = colour

		}
	}

	fmt.Println("total distance is: ", distance)
}
