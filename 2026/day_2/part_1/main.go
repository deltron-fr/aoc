package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	inputFile := flag.String("file", "input.txt", "input file")
	if *inputFile == "" {
		log.Fatal("abort, no input file")
	}

	colours := map[string]int{
		"r": 0,
		"o": 1,
		"y": 2,
		"g": 3,
		"b": 4,
		"v": 5,
	}

	f, err := os.Open(*inputFile)
	if err != nil {
		fmt.Printf("couldn't open file: %v", err)
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Split(bufio.ScanBytes)

	distance := 0
	currentColour := "r"

	for scanner.Scan() {
		colour := scanner.Text()

		if _, ok := colours[colour]; !ok {
			continue
		}

		if colour == currentColour {
			distance += 6
			currentColour = colour
			continue
		}

		if colours[colour]-colours[currentColour] < 0 {
			distance += (colours[colour] - colours[currentColour]) + 6
			currentColour = colour
			continue
		}

		distance += colours[colour] - colours[currentColour]
		currentColour = colour
	}

	fmt.Println("total distance is: ", distance)
}
