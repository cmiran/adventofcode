package main

import (
	"bytes"
	"fmt"
	"os"
)

func usage() {
	fmt.Fprintf(os.Stderr, "usage: %s [inputfile]\n", os.Args[0])
	os.Exit(2)
}

func main() {
	if len(os.Args) != 2 {
		usage()
	}

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("Error reading file:", err)
		os.Exit(2)
	}

	data = bytes.TrimSpace(data)
	grid := bytes.Split(data, []byte("\n"))

	rows := len(grid)
	cols := len(grid[0])

	var count int

	for row := range rows - 1 {
		for col := range cols - 1 {
			if string(grid[row][col]) == "#" {
				for i, v := range grid[row][col+1:] {
					if row+i+1 >= rows || col+i+1 >= cols {
						break
					}

					if string(v) == "#" &&
						string(grid[row+i+1][col]) == "#" &&
						string(grid[row+i+1][col+i+1]) == "#" {
						count++
					}
				}
			}
		}
	}

	fmt.Printf("Count of squares: %d\n", count)
}
