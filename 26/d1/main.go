package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
)

func readLines(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return lines, nil
}

func main() {
	// lines, err := readLines("test.txt")
	lines, err := readLines("input.txt")

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	s := []int{0, 0, 0}
	m := map[int]int{}
	m[0] = math.MaxInt

	for _, line := range lines {
		ll, _ := strconv.Atoi(line)
		m[ll] = m[ll] + 1
	}

	for k, v := range m {
		if v < m[s[0]] {
			if v < m[s[1]] {
				if v < m[s[2]] {
					s[0] = s[1]
					s[1] = s[2]
					s[2] = k
				} else {
					s[0] = s[1]
					s[1] = k
				}
			} else {
				s[0] = k
			}
		}

		fmt.Println(s)
	}

	fmt.Println("sol: ", s[0]*s[1]*s[2])
}
