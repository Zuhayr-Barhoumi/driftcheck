package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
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

	map1 := parseLines(lines1)

	map2 := parseLines(lines2)

	if compareMaps(map1, map2, file1, file2) != 0 {
		os.Exit(1)
	} else {
		fmt.Println("No differences found.")
	}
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

func parseLines(lines []string) map[string]string {
	result := make(map[string]string)

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			result[key] = value
		}
	}
	return result
}

func compareMaps(map1, map2 map[string]string, file1, file2 string) int {
	foundDifference := false
	for key, value1 := range map1 {
		if value2, exists := map2[key]; exists {
			if value1 != value2 {
				foundDifference = true
				fmt.Printf("Difference for key '%s': '%s' vs '%s'\n", key, value1, value2)
			}
		} else {
			foundDifference = true
			fmt.Printf("Key '%s' exists in %s but not in %s\n", key, file1, file2)
		}
	}

	for key := range map2 {
		if _, exists := map1[key]; !exists {
			foundDifference = true
			fmt.Printf("Key '%s' exists in %s but not in %s\n", key, file2, file1)
		}
	}
	if foundDifference {
		return 1
	}

	return 0
}
