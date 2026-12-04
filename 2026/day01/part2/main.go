package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
)

func usage() {
	fmt.Fprintf(os.Stderr, "usage: %s [inputfile]\n", os.Args[0])
	os.Exit(2)
}

func main() {
	if len(os.Args) < 2 {
		usage()
	}

	file, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Println("Error opening file:", err)
		os.Exit(2)
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)

	var ids []int

	// 3. Convert each string token to an integer
	for scanner.Scan() {
		num, err := strconv.Atoi(scanner.Text())
		if err != nil {
			fmt.Println("Invalid number:", scanner.Text())
			continue
		}
		ids = append(ids, num)
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
		os.Exit(2)
	}

	counter := make(map[int]int)

	for _, v := range ids {
		counter[v]++
	}

	var a, b, c int

	counter[0] = math.MaxInt

	for v, count := range counter {
		if count < counter[a] {
			c = b
			b = a
			a = v
		} else if count < counter[b] {
			c = b
			b = v
		} else if count < counter[c] {
			c = v
		}
	}

	fmt.Printf("Result: %d*%d*%d = %d\n", a, b, c, a*b*c)
}
