package main

import (
	"fmt"
	"os"
	"strings"
)

func usage() {
	fmt.Fprintf(os.Stderr, "usage: %s [inputfile]\n", os.Args[0])
	os.Exit(2)
}

const (
	r = iota + 1
	o
	y
	g
	b
	v
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}

	content, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("Error reading file:", err)
		os.Exit(2)
	}

	program := strings.TrimSpace(string(content))
	counter := make(map[string]int)

	for _, v := range program {
		counter[string(v)]++
	}

	weights := map[string]int{
		"r": r,
		"o": o,
		"y": y,
		"g": g,
		"b": b,
		"v": v,
	}
	pos := "r"
	dist := 0

	for _, v := range "rvbgyo" {
		c := string(v)

		if counter[c] == 0 {
			continue
		}

		if pos == c {
			dist += 6
		} else if weights[pos] < weights[c] {
			dist += weights[c] - weights[pos]
		} else if weights[pos] > weights[c] {
			dist += 6 - weights[pos] + weights[c]
		}

		dist += 6 * (counter[c] - 1)
		pos = c
	}

	fmt.Printf("Distance: %d\n", dist)
}
