package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: driftcheck <file1> <file2>")
		os.Exit(1)
	}

	file1 := os.Args[1]
	file2 := os.Args[2]

	lines1, err := readLines(file1)
	if err != nil {
		fmt.Println("Error reading file1:", err)
		os.Exit(1)
	}

	lines2, err := readLines(file2)
	if err != nil {
		fmt.Println("Error reading file2:", err)
		os.Exit(1)
	}

	compareLines(lines1, lines2)

	fmt.Println("File 1 lines:", len(lines1))
	fmt.Println("File 2 lines:", len(lines2))

	fmt.Println("Comparing files:", file1, "and", file2)
}

func readLines(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	return lines, scanner.Err()
}

func compareLines(lines1, lines2 []string) {
	lineMap := make(map[string]bool)

	for _, line := range lines1 {
		lineMap[line] = true
	}

	for _, line := range lines2 {
		if !lineMap[line] {
			fmt.Println("Line in file2 not in file1:", line)
		}
	}
}
