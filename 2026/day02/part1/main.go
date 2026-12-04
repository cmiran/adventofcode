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
		fmt.Println("Error opening file:", err)
		os.Exit(2)
	}

	program := strings.TrimSpace(string(content))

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

	for _, v := range program {
		c := string(v)

		if pos == c {
			dist += 6
		} else if weights[pos] < weights[c] {
			dist += weights[c] - weights[pos]
		} else if weights[pos] > weights[c] {
			dist += 6 - weights[pos] + weights[c]
		}

		pos = c
	}

	fmt.Printf("Distance: %d\n", dist)
}
