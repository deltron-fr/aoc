package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
)

func main() {
	file := flag.String("file", "input.txt", "required input file")
	if *file == "" {
		log.Fatal("input file is required")
	}

	counter := make(map[int]int)

	f, err := os.Open(*file)
	if err != nil {
		fmt.Printf("could not open file: %v", err)
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		i := scanner.Text()
		no, err := strconv.Atoi(i)
		if err != nil {
			fmt.Printf("could not convert number: %v", err)
			return
		}

		if _, ok := counter[no]; ok {
			counter[no]++
			continue
		}

		counter[no] = 1
	}

	keys := make([]int, 0, len(counter))
	for k := range counter {
		keys = append(keys, k)
	}

	slices.SortFunc(keys, func(a, b int) int {
		return counter[b] - counter[a]
	})

	total := 1
	for _, k := range keys[len(keys)-3:] {
		total *= k
	}

	fmt.Println("your total is ", total)
}
