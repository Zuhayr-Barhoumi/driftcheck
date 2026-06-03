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

	fmt.Println("File 1 lines:", len(lines1))
	fmt.Println("File 2 lines:", len(lines2))

	fmt.Println("Comparing files:", file1, "and", file2)

	compareMaps(map1, map2)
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

func compareMaps(map1, map2 map[string]string) {
	for key, value1 := range map1 {
		if value2, exists := map2[key]; exists {
			if value1 != value2 {
				fmt.Printf("Difference for key '%s': '%s' vs '%s'\n", key, value1, value2)
			}
		} else {
			fmt.Printf("Key '%s' exists in file 1 but not in file 2\n", key)
		}
	}

	for key := range map2 {
		if _, exists := map1[key]; !exists {
			fmt.Printf("Key '%s' exists in file 2 but not in file 1\n", key)
		}
	}
}
